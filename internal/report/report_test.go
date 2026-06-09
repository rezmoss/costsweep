package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rezmoss/costsweep/internal/finding"
)

func sample() []finding.Finding {
	return []finding.Finding{
		{Type: "idle-eip", Resource: "52.1.1.1", Region: "us-east-1", MonthlyUSD: 3.65},
		{Type: "rightsizing-terminate", Resource: "i-abc", Region: "us-east-1", MonthlyUSD: 30.0},
		{Type: "unattached-ebs", Resource: "vol-xyz", Region: "us-east-1", MonthlyUSD: 8.0},
	}
}

func TestSummarizeSortsAndTotals(t *testing.T) {
	s := Summarize(sample())

	// biggest first
	if s.Findings[0].Type != "rightsizing-terminate" {
		t.Errorf("first finding = %q, want rightsizing-terminate", s.Findings[0].Type)
	}
	// 3.65+30+8 = 41.65/mo -> 499.80/yr
	if got := s.TotalMonthly; got < 41.64 || got > 41.66 {
		t.Errorf("TotalMonthly = %.2f, want 41.65", got)
	}
	if got := s.TotalAnnual; got < 499.7 || got > 499.9 {
		t.Errorf("TotalAnnual = %.2f, want 499.80", got)
	}
	if s.Count != 3 {
		t.Errorf("Count = %d, want 3", s.Count)
	}
	if s.ByType["unattached-ebs"] != 96.0 {
		t.Errorf("ByType[unattached-ebs] = %.2f, want 96.00", s.ByType["unattached-ebs"])
	}
}

func TestOverThreshold(t *testing.T) {
	s := Summarize(sample()) // ~$500/yr
	if !s.OverThreshold(400) {
		t.Error("expected $500/yr to be over a $400 limit")
	}
	if s.OverThreshold(1000) {
		t.Error("did not expect $500/yr to exceed a $1000 limit")
	}
}

func TestWriteTableHasTotal(t *testing.T) {
	var buf bytes.Buffer
	WriteTable(&buf, Summarize(sample()))
	out := buf.String()
	if !strings.Contains(out, "TOTAL (3 findings)") {
		t.Errorf("table missing total line:\n%s", out)
	}
}

func TestWriteJSONRoundTrips(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, Summarize(sample())); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "total_annual_usd") {
		t.Error("JSON missing total_annual_usd field")
	}
}

func TestEmptySummary(t *testing.T) {
	var buf bytes.Buffer
	WriteTable(&buf, Summarize(nil))
	if !strings.Contains(buf.String(), "No waste found") {
		t.Error("empty table should say no waste found")
	}
}
