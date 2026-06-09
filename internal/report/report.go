// Package report renders findings (table/JSON/markdown), totals them, and owns
// the CI-gate threshold.
package report

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/rezmoss/costsweep/internal/finding"
)

// Summary is the rolled-up scan.
type Summary struct {
	Findings     []finding.Finding  `json:"findings"`
	TotalMonthly float64            `json:"total_monthly_usd"`
	TotalAnnual  float64            `json:"total_annual_usd"`
	ByType       map[string]float64 `json:"annual_by_type_usd"`
	Count        int                `json:"count"`
}

// Summarize sorts biggest-waste-first and totals, so all renderers share order.
func Summarize(findings []finding.Finding) Summary {
	sorted := make([]finding.Finding, len(findings))
	copy(sorted, findings)
	slices.SortStableFunc(sorted, func(a, b finding.Finding) int {
		return cmp.Compare(b.MonthlyUSD, a.MonthlyUSD)
	})

	s := Summary{Findings: sorted, ByType: map[string]float64{}, Count: len(sorted)}
	for _, f := range sorted {
		s.TotalMonthly += f.MonthlyUSD
		s.ByType[f.Type] += f.AnnualUSD()
	}
	s.TotalAnnual = s.TotalMonthly * 12
	return s
}

// OverThreshold reports annual total >= limit. Limit 0 fails on any waste.
func (s Summary) OverThreshold(annualLimit float64) bool {
	return s.TotalAnnual >= annualLimit
}

// WriteTable renders the human view. Columns hand-sized, no table dep.
func WriteTable(w io.Writer, s Summary) {
	if s.Count == 0 {
		fmt.Fprintln(w, "No waste found. Either you're tidy or the scanners lack permissions.")
		return
	}
	fmt.Fprintf(w, "%-22s %-20s %-12s %10s %10s\n", "TYPE", "RESOURCE", "REGION", "MONTHLY", "ANNUAL")
	fmt.Fprintln(w, strings.Repeat("-", 78))
	for _, f := range s.Findings {
		fmt.Fprintf(w, "%-22s %-20s %-12s %9.2f %9.0f\n",
			trunc(f.Type, 22), trunc(f.Resource, 20), trunc(f.Region, 12), f.MonthlyUSD, f.AnnualUSD())
	}
	fmt.Fprintln(w, strings.Repeat("-", 78))
	fmt.Fprintf(w, "%-56s %9.2f %9.0f\n",
		fmt.Sprintf("TOTAL (%d findings)", s.Count), s.TotalMonthly, s.TotalAnnual)
}

// WriteJSON emits the indented summary.
func WriteJSON(w io.Writer, s Summary) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(s)
}

// WriteMarkdown renders a table for a PR comment / GitHub step summary.
func WriteMarkdown(w io.Writer, s Summary) {
	fmt.Fprintf(w, "### 💸 costsweep: $%.0f/yr of estimated waste across %d findings\n\n",
		s.TotalAnnual, s.Count)
	if s.Count == 0 {
		fmt.Fprintln(w, "_No waste found._")
		return
	}
	fmt.Fprintln(w, "| Type | Resource | Region | Monthly | Annual |")
	fmt.Fprintln(w, "|------|----------|--------|--------:|-------:|")
	for _, f := range s.Findings {
		fmt.Fprintf(w, "| %s | `%s` | %s | $%.2f | $%.0f |\n",
			f.Type, f.Resource, f.Region, f.MonthlyUSD, f.AnnualUSD())
	}
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "…"
}
