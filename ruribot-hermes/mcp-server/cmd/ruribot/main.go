// Command ruribot serves the Ruri MCP endpoints.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata" // the distroless image has no tzdata; later prompts use Asia/Manila

	"ruribot/internal/core"
	"ruribot/internal/mcpserver"
	"ruribot/internal/store"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// importCore loads the embedded synthetic core into the store.
func importCore(ctx context.Context, st *store.Store) error {
	cs, ls, err := core.Seed()
	if err != nil {
		return err
	}
	asOf, err := st.ImportCore(ctx, cs, ls)
	if err != nil {
		return err
	}
	log.Printf("ruribot: core import: %d customers, %d loans, as_of %s", len(cs), len(ls), asOf.Format(time.RFC3339))
	return nil
}

// purge applies the retention rule (D24). It logs counts only, and a failure never stops the server.
func purge(ctx context.Context, st *store.Store) {
	n, err := st.Purge(ctx)
	if err != nil {
		log.Printf("ruribot: purge failed: %v", err)
		return
	}
	log.Printf("ruribot: purge: %d cases, %d audit rows, %d consents", n.Cases, n.Audit, n.Consents)
}

// daily re-imports the core and purges at 01:00 Asia/Manila every day until ctx is cancelled.
func daily(ctx context.Context, st *store.Store) {
	loc, err := time.LoadLocation("Asia/Manila")
	if err != nil {
		loc = time.FixedZone("Asia/Manila", 8*3600)
	}
	for {
		now := time.Now().In(loc)
		next := time.Date(now.Year(), now.Month(), now.Day(), 1, 0, 0, 0, loc)
		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if err := importCore(ctx, st); err != nil {
			log.Printf("ruribot: core import failed: %v", err)
		}
		purge(ctx, st)
	}
}

func main() {
	handler, err := mcpserver.New(mcpserver.Config{
		CustomerToken: os.Getenv("MCP_CUSTOMER_TOKEN"),
		TellerToken:   os.Getenv("MCP_TELLER_TOKEN"),
		MediaPrefix:   env("HERMES_MEDIA_PREFIX", "/opt/data/cache"),
		MediaRoot:     env("HERMES_MEDIA_ROOT", "/media/customer"),
	})
	if err != nil {
		log.Fatalf("ruribot: invalid configuration (check MCP_CUSTOMER_TOKEN and MCP_TELLER_TOKEN): %v", err)
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("ruribot: DATABASE_URL is required (postgres://user:password@host:5432/db?sslmode=disable)")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, dbURL)
	if err != nil {
		log.Fatalf("ruribot: database: %v", err)
	}
	defer st.Close()
	if err := importCore(ctx, st); err != nil {
		log.Fatalf("ruribot: core import: %v", err)
	}
	purge(ctx, st)
	go daily(ctx, st)

	srv := &http.Server{
		Addr:              env("MCP_ADDR", ":9000"),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		log.Printf("ruribot: MCP listening on %s", srv.Addr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("ruribot: %v", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("ruribot: shutdown: %v", err)
		}
	}
}
