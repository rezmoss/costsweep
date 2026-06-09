// Package finding is the type every scanner emits and report consumes.
package finding

import "fmt"

// Severity ranks findings for sort/gate. Set by scanner, not by dollar amount.
type Severity int

const (
	Low Severity = iota
	Medium
	High
)

func (s Severity) String() string {
	switch s {
	case High:
		return "HIGH"
	case Medium:
		return "MED"
	default:
		return "LOW"
	}
}

// Finding is one piece of priced waste. Monthly stored, annual derived.
type Finding struct {
	Type       string   `json:"type"`        // e.g. "unattached-ebs"
	Resource   string   `json:"resource"`    // ARN or ID
	Region     string   `json:"region"`
	MonthlyUSD float64  `json:"monthly_usd"`
	Detail     string   `json:"detail"`
	Action     string   `json:"action"`
	Severity   Severity `json:"severity"`
}

func (f Finding) AnnualUSD() float64 { return f.MonthlyUSD * 12 }

// String is a one-line form for logs.
func (f Finding) String() string {
	return fmt.Sprintf("[%s] %s %s — $%.2f/mo ($%.0f/yr): %s",
		f.Severity, f.Type, f.Resource, f.MonthlyUSD, f.AnnualUSD(), f.Action)
}
