// Package pricing estimates dollars from a static price book (offline,
// auditable). us-east-1 base rates scaled by a per-region multiplier — close
// enough for "worth deleting?".
package pricing

import "strings"

// ebsGiBMonth: USD/GiB/mo per EBS type, us-east-1.
var ebsGiBMonth = map[string]float64{
	"gp3":      0.08,
	"gp2":      0.10,
	"io1":      0.125,
	"io2":      0.125,
	"st1":      0.045,
	"sc1":      0.015,
	"standard": 0.05,
}

// snapshotGiBMonth: EBS snapshot rate (standard), us-east-1.
const snapshotGiBMonth = 0.05

// elasticIPMonth: idle IPv4, $0.005/hr since Feb 2024 * ~730 hrs.
const elasticIPMonth = 0.005 * 730 // ≈ $3.65

// regionMultiplier: approx us-east-1 -> region scaling, not invoice-exact.
var regionMultiplier = map[string]float64{
	"us-east-1":      1.00,
	"us-east-2":      1.00,
	"us-west-2":      1.00,
	"us-west-1":      1.08,
	"eu-west-1":      1.05,
	"eu-central-1":   1.08,
	"ap-southeast-1": 1.12,
	"ap-southeast-2": 1.15,
	"ap-northeast-1": 1.13,
	"sa-east-1":      1.30,
}

func multiplier(region string) float64 {
	if m, ok := regionMultiplier[region]; ok {
		return m
	}
	return 1.10 // unknown region
}

// EBSMonthly estimates a volume's monthly cost. Unknown type -> gp2 (never 0).
func EBSMonthly(volType string, sizeGiB int, region string) float64 {
	rate, ok := ebsGiBMonth[strings.ToLower(volType)]
	if !ok {
		rate = ebsGiBMonth["gp2"]
	}
	return rate * float64(sizeGiB) * multiplier(region)
}

// SnapshotMonthly estimates a snapshot's monthly cost.
func SnapshotMonthly(sizeGiB int, region string) float64 {
	return snapshotGiBMonth * float64(sizeGiB) * multiplier(region)
}

// ElasticIPMonthly is one idle IPv4's monthly cost.
func ElasticIPMonthly(region string) float64 {
	return elasticIPMonth * multiplier(region)
}
