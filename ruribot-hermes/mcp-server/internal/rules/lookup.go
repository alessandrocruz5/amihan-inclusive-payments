package rules

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
)

// Bank-records lookup against the bank export. Exact name matching only (NamesEqual): never fuzzy-match a
// customer. More than one match is ambiguous, for the officer to confirm; the code never picks one.
// No score and no payer judgement: only counts of loans by status, as recorded.

// loanStatuses is the summary key order (S12 #14).
var loanStatuses = []string{"paid_on_time", "paid_late", "open", "written_off"}

// Customer is one row of customers.csv.
type Customer struct {
	CustomerID, FullName, BirthDate, Address, MemberSince string
}

// Loan is one row of loans.csv. Every field is the CSV text, as recorded.
type Loan struct {
	LoanID     string `json:"loan_id"`
	CustomerID string `json:"customer_id"`
	Product    string `json:"product"`
	AmountPHP  string `json:"amount_php"`
	Released   string `json:"released"`
	Due        string `json:"due"`
	Status     string `json:"status"`
}

// Lookup is the result of LookupCustomer. Status: not_found, ambiguous or found.
type Lookup struct {
	Status      string
	CustomerID  string
	MemberSince string
	Address     string
	Loans       []Loan
	Summary     map[string]int
	Candidates  []string
}

// MarshalJSON writes exactly the Python key set for each status.
func (l Lookup) MarshalJSON() ([]byte, error) {
	switch l.Status {
	case "ambiguous":
		return json.Marshal(struct {
			Status     string   `json:"status"`
			Candidates []string `json:"candidates"`
		}{l.Status, nonNil(l.Candidates)})
	case "found":
		loans := l.Loans
		if loans == nil {
			loans = []Loan{}
		}
		return json.Marshal(struct {
			Status      string         `json:"status"`
			CustomerID  string         `json:"customer_id"`
			MemberSince string         `json:"member_since"`
			Address     string         `json:"address"`
			Loans       []Loan         `json:"loans"`
			Summary     map[string]int `json:"summary"`
		}{l.Status, l.CustomerID, l.MemberSince, l.Address, loans, l.Summary})
	}
	return json.Marshal(struct {
		Status string `json:"status"`
	}{l.Status})
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// LookupCustomer finds the applicant in the bank export by exact name.
func LookupCustomer(applicant string, cs []Customer, ls []Loan) Lookup {
	var matches []Customer
	for _, c := range cs {
		if NamesEqual(applicant, c.FullName) {
			matches = append(matches, c)
		}
	}
	switch len(matches) {
	case 0:
		return Lookup{Status: "not_found"}
	case 1:
	default:
		ids := make([]string, len(matches))
		for i, c := range matches {
			ids[i] = c.CustomerID
		}
		return Lookup{Status: "ambiguous", Candidates: ids}
	}
	c := matches[0]
	loans := []Loan{}
	summary := map[string]int{}
	for _, s := range loanStatuses {
		summary[s] = 0
	}
	for _, ln := range ls {
		if ln.CustomerID == c.CustomerID {
			loans = append(loans, ln)
			if _, ok := summary[ln.Status]; ok {
				summary[ln.Status]++
			}
		}
	}
	return Lookup{Status: "found", CustomerID: c.CustomerID, MemberSince: c.MemberSince, Address: c.Address,
		Loans: loans, Summary: summary}
}

// readCSV returns each data row as {header: value}. Every name in need must be a header.
func readCSV(r io.Reader, need ...string) ([]map[string]string, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("csv: no header")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[h] = i
	}
	for _, n := range need {
		if _, ok := col[n]; !ok {
			return nil, fmt.Errorf("csv: missing column %q", n)
		}
	}
	out := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		m := map[string]string{}
		for _, n := range need {
			m[n] = row[col[n]]
		}
		out = append(out, m)
	}
	return out, nil
}

// ParseCustomersCSV reads customers.csv (header-driven).
func ParseCustomersCSV(r io.Reader) ([]Customer, error) {
	rows, err := readCSV(r, "customer_id", "full_name", "birth_date", "address", "member_since")
	if err != nil {
		return nil, fmt.Errorf("customers.csv: %w", err)
	}
	out := make([]Customer, len(rows))
	for i, m := range rows {
		out[i] = Customer{CustomerID: m["customer_id"], FullName: m["full_name"], BirthDate: m["birth_date"],
			Address: m["address"], MemberSince: m["member_since"]}
	}
	return out, nil
}

// ParseLoansCSV reads loans.csv (header-driven).
func ParseLoansCSV(r io.Reader) ([]Loan, error) {
	rows, err := readCSV(r, "loan_id", "customer_id", "product", "amount_php", "released", "due", "status")
	if err != nil {
		return nil, fmt.Errorf("loans.csv: %w", err)
	}
	out := make([]Loan, len(rows))
	for i, m := range rows {
		out[i] = Loan{LoanID: m["loan_id"], CustomerID: m["customer_id"], Product: m["product"],
			AmountPHP: m["amount_php"], Released: m["released"], Due: m["due"], Status: m["status"]}
	}
	return out, nil
}
