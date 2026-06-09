// Package scan holds the scanners and the narrow AWS interfaces they use —
// small enough that SDK clients and test fakes both satisfy them.
package scan

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/rezmoss/costsweep/internal/finding"
)

// EC2API is the EC2 client subset the scanners use.
type EC2API interface {
	DescribeVolumes(context.Context, *ec2.DescribeVolumesInput, ...func(*ec2.Options)) (*ec2.DescribeVolumesOutput, error)
	DescribeAddresses(context.Context, *ec2.DescribeAddressesInput, ...func(*ec2.Options)) (*ec2.DescribeAddressesOutput, error)
	DescribeSnapshots(context.Context, *ec2.DescribeSnapshotsInput, ...func(*ec2.Options)) (*ec2.DescribeSnapshotsOutput, error)
}

// CostExplorerAPI is the CE client subset we use. CE is global (us-east-1).
type CostExplorerAPI interface {
	GetRightsizingRecommendation(context.Context, *costexplorer.GetRightsizingRecommendationInput, ...func(*costexplorer.Options)) (*costexplorer.GetRightsizingRecommendationOutput, error)
	GetCostAndUsage(context.Context, *costexplorer.GetCostAndUsageInput, ...func(*costexplorer.Options)) (*costexplorer.GetCostAndUsageOutput, error)
}

// Scanner is one source of waste. Returns errors (e.g. missing IAM) instead of
// panicking, so one failure degrades the run rather than killing it.
type Scanner interface {
	Name() string
	Scan(ctx context.Context) ([]finding.Finding, error)
}

// Run executes every scanner, concatenating findings. Failures are collected,
// not fatal.
func Run(ctx context.Context, scanners []Scanner) ([]finding.Finding, []error) {
	var all []finding.Finding
	var errs []error
	for _, s := range scanners {
		found, err := s.Scan(ctx)
		if err != nil {
			errs = append(errs, &ScannerError{Scanner: s.Name(), Err: err})
			continue
		}
		all = append(all, found...)
	}
	return all, errs
}

// ScannerError tags an error with the scanner that produced it.
type ScannerError struct {
	Scanner string
	Err     error
}

func (e *ScannerError) Error() string { return e.Scanner + ": " + e.Err.Error() }
func (e *ScannerError) Unwrap() error { return e.Err }

// deref helpers: SDK fields are pointers; collapse nil to zero.
func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func i32(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}
