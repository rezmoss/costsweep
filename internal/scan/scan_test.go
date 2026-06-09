package scan

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	cetypes "github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// fakeEC2 satisfies EC2API from in-memory slices.
type fakeEC2 struct {
	volumes   []ec2types.Volume
	addresses []ec2types.Address
	snapshots []ec2types.Snapshot
}

func (f *fakeEC2) DescribeVolumes(_ context.Context, _ *ec2.DescribeVolumesInput, _ ...func(*ec2.Options)) (*ec2.DescribeVolumesOutput, error) {
	return &ec2.DescribeVolumesOutput{Volumes: f.volumes}, nil
}
func (f *fakeEC2) DescribeAddresses(_ context.Context, _ *ec2.DescribeAddressesInput, _ ...func(*ec2.Options)) (*ec2.DescribeAddressesOutput, error) {
	return &ec2.DescribeAddressesOutput{Addresses: f.addresses}, nil
}
func (f *fakeEC2) DescribeSnapshots(_ context.Context, _ *ec2.DescribeSnapshotsInput, _ ...func(*ec2.Options)) (*ec2.DescribeSnapshotsOutput, error) {
	return &ec2.DescribeSnapshotsOutput{Snapshots: f.snapshots}, nil
}

func TestUnattachedVolumeScanner(t *testing.T) {
	ec2c := &fakeEC2{volumes: []ec2types.Volume{{
		VolumeId:   aws.String("vol-0deadbeef"),
		Size:       aws.Int32(100),
		VolumeType: ec2types.VolumeTypeGp3,
		State:      ec2types.VolumeStateAvailable,
	}}}
	s := &UnattachedVolumeScanner{Client: ec2c, Region: "us-east-1"}

	got, err := s.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1", len(got))
	}
	// 100 GiB gp3 us-east-1 = $8/mo
	if got[0].MonthlyUSD != 8.0 {
		t.Errorf("monthly = %.2f, want 8.00", got[0].MonthlyUSD)
	}
	if got[0].Resource != "vol-0deadbeef" {
		t.Errorf("resource = %q", got[0].Resource)
	}
}

func TestIdleAddressScannerSkipsAssociated(t *testing.T) {
	ec2c := &fakeEC2{addresses: []ec2types.Address{
		{PublicIp: aws.String("52.0.0.1"), AssociationId: aws.String("eipassoc-1")}, // used
		{PublicIp: aws.String("52.0.0.2")},                                          // idle
	}}
	s := &IdleAddressScanner{Client: ec2c, Region: "us-east-1"}

	got, err := s.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1 (only the idle EIP)", len(got))
	}
	if got[0].Resource != "52.0.0.2" {
		t.Errorf("flagged the wrong address: %q", got[0].Resource)
	}
}

func TestStaleSnapshotScannerRespectsAge(t *testing.T) {
	fixed := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	Now = func() time.Time { return fixed }
	defer func() { Now = time.Now }()

	ec2c := &fakeEC2{snapshots: []ec2types.Snapshot{
		{SnapshotId: aws.String("snap-old"), VolumeSize: aws.Int32(200), StartTime: aws.Time(fixed.Add(-120 * 24 * time.Hour))},
		{SnapshotId: aws.String("snap-new"), VolumeSize: aws.Int32(200), StartTime: aws.Time(fixed.Add(-10 * 24 * time.Hour))},
	}}
	s := &StaleSnapshotScanner{Client: ec2c, Region: "us-east-1", MaxAge: 90 * 24 * time.Hour}

	got, err := s.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Resource != "snap-old" {
		t.Fatalf("expected only snap-old, got %+v", got)
	}
}

type fakeCE struct {
	recs []cetypes.RightsizingRecommendation
}

func (f *fakeCE) GetRightsizingRecommendation(_ context.Context, _ *costexplorer.GetRightsizingRecommendationInput, _ ...func(*costexplorer.Options)) (*costexplorer.GetRightsizingRecommendationOutput, error) {
	return &costexplorer.GetRightsizingRecommendationOutput{RightsizingRecommendations: f.recs}, nil
}
func (f *fakeCE) GetCostAndUsage(_ context.Context, _ *costexplorer.GetCostAndUsageInput, _ ...func(*costexplorer.Options)) (*costexplorer.GetCostAndUsageOutput, error) {
	return &costexplorer.GetCostAndUsageOutput{}, nil
}

func TestRightsizingScannerTerminate(t *testing.T) {
	cec := &fakeCE{recs: []cetypes.RightsizingRecommendation{{
		RightsizingType: cetypes.RightsizingTypeTerminate,
		CurrentInstance: &cetypes.CurrentInstance{ResourceId: aws.String("i-1234idle")},
		TerminateRecommendationDetail: &cetypes.TerminateRecommendationDetail{
			EstimatedMonthlySavings: aws.String("30.00"),
		},
	}}}
	s := &RightsizingScanner{Client: cec}

	got, err := s.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1", len(got))
	}
	if got[0].MonthlyUSD != 30.0 {
		t.Errorf("monthly = %.2f, want 30.00", got[0].MonthlyUSD)
	}
	if got[0].Type != "rightsizing-terminate" {
		t.Errorf("type = %q", got[0].Type)
	}
}

func TestRunCollectsAcrossScanners(t *testing.T) {
	ec2c := &fakeEC2{
		volumes:   []ec2types.Volume{{VolumeId: aws.String("vol-1"), Size: aws.Int32(50), VolumeType: ec2types.VolumeTypeGp3, State: ec2types.VolumeStateAvailable}},
		addresses: []ec2types.Address{{PublicIp: aws.String("52.0.0.9")}},
	}
	scanners := []Scanner{
		&UnattachedVolumeScanner{Client: ec2c, Region: "us-east-1"},
		&IdleAddressScanner{Client: ec2c, Region: "us-east-1"},
	}
	found, errs := Run(context.Background(), scanners)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(found) != 2 {
		t.Fatalf("got %d findings across scanners, want 2", len(found))
	}
}
