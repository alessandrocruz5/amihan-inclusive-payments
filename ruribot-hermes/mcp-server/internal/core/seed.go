// Package core holds the synthetic core-banking export that the server imports at startup.
package core

import (
	"embed"

	"ruribot/internal/rules"
)

//go:embed seed/*.csv
var seedFS embed.FS

// Seed parses the embedded synthetic customers.csv and loans.csv, in file order.
func Seed() ([]rules.Customer, []rules.Loan, error) {
	cf, err := seedFS.Open("seed/customers.csv")
	if err != nil {
		return nil, nil, err
	}
	defer cf.Close()
	cs, err := rules.ParseCustomersCSV(cf)
	if err != nil {
		return nil, nil, err
	}
	lf, err := seedFS.Open("seed/loans.csv")
	if err != nil {
		return nil, nil, err
	}
	defer lf.Close()
	ls, err := rules.ParseLoansCSV(lf)
	if err != nil {
		return nil, nil, err
	}
	return cs, ls, nil
}
