package finding

import (
	"strings"
	"testing"
)

func TestAnnualUSD(t *testing.T) {
	f := Finding{MonthlyUSD: 9.0}
	if got := f.AnnualUSD(); got != 108.0 {
		t.Fatalf("AnnualUSD() = %v, want 108", got)
	}
}

func TestSeverityString(t *testing.T) {
	cases := map[Severity]string{Low: "LOW", Medium: "MED", High: "HIGH"}
	for sev, want := range cases {
		if got := sev.String(); got != want {
			t.Errorf("Severity(%d).String() = %q, want %q", sev, got, want)
		}
	}
}

func TestStringContainsAnnual(t *testing.T) {
	f := Finding{Type: "unattached-ebs", Resource: "vol-1", MonthlyUSD: 10, Severity: Medium, Action: "delete"}
	got := f.String()
	if want := "$120/yr"; !strings.Contains(got, want) {
		t.Errorf("String() = %q, want it to contain %q", got, want)
	}
}

