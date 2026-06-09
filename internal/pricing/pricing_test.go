package pricing

import (
	"math"
	"testing"
)

func almost(a, b float64) bool { return math.Abs(a-b) < 0.001 }

func TestEBSMonthly(t *testing.T) {
	// 100 * 0.08 * 1.0 = 8.00
	if got := EBSMonthly("gp3", 100, "us-east-1"); !almost(got, 8.0) {
		t.Errorf("gp3 100GiB = %v, want 8.0", got)
	}
	// gp2 > gp3, the basis of a rec
	if EBSMonthly("gp2", 100, "us-east-1") <= EBSMonthly("gp3", 100, "us-east-1") {
		t.Error("expected gp2 to cost more than gp3")
	}
	// unknown type mustn't price to 0
	if got := EBSMonthly("mystery", 50, "us-east-1"); got == 0 {
		t.Error("unknown volume type priced at 0")
	}
}

func TestRegionMultiplierApplied(t *testing.T) {
	base := EBSMonthly("gp3", 100, "us-east-1")
	saoPaulo := EBSMonthly("gp3", 100, "sa-east-1")
	if saoPaulo <= base {
		t.Errorf("sa-east-1 (%.2f) should exceed us-east-1 (%.2f)", saoPaulo, base)
	}
}

func TestElasticIPMonthly(t *testing.T) {
	// 0.005 * 730 ≈ 3.65
	if got := ElasticIPMonthly("us-east-1"); !almost(got, 3.65) {
		t.Errorf("idle EIP = %v, want ~3.65", got)
	}
}

func TestSnapshotMonthly(t *testing.T) {
	// 200 * 0.05 = 10.00
	if got := SnapshotMonthly(200, "us-east-1"); !almost(got, 10.0) {
		t.Errorf("snapshot 200GiB = %v, want 10.0", got)
	}
}
