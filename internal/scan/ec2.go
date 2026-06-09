package scan

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/rezmoss/costsweep/internal/finding"
	"github.com/rezmoss/costsweep/internal/pricing"
)

// Now is overridable for deterministic snapshot-age tests.
var Now = time.Now

// UnattachedVolumeScanner finds "available" (detached) EBS volumes, still billed.
type UnattachedVolumeScanner struct {
	Client EC2API
	Region string
}

func (s *UnattachedVolumeScanner) Name() string { return "unattached-ebs" }

func (s *UnattachedVolumeScanner) Scan(ctx context.Context) ([]finding.Finding, error) {
	var out []finding.Finding
	p := ec2.NewDescribeVolumesPaginator(s.Client, &ec2.DescribeVolumesInput{
		Filters: []ec2types.Filter{{
			Name:   aws.String("status"),
			Values: []string{string(ec2types.VolumeStateAvailable)},
		}},
	})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, v := range page.Volumes {
			size := int(i32(v.Size))
			monthly := pricing.EBSMonthly(string(v.VolumeType), size, s.Region)
			out = append(out, finding.Finding{
				Type:       s.Name(),
				Resource:   str(v.VolumeId),
				Region:     s.Region,
				MonthlyUSD: monthly,
				Detail:     fmt.Sprintf("%d GiB %s volume, unattached", size, v.VolumeType),
				Action:     "snapshot if needed, then delete the volume",
				Severity:   finding.Medium,
			})
		}
	}
	return out, nil
}

// IdleAddressScanner finds unassociated Elastic IPs (billed since 2024).
type IdleAddressScanner struct {
	Client EC2API
	Region string
}

func (s *IdleAddressScanner) Name() string { return "idle-eip" }

func (s *IdleAddressScanner) Scan(ctx context.Context) ([]finding.Finding, error) {
	resp, err := s.Client.DescribeAddresses(ctx, &ec2.DescribeAddressesInput{})
	if err != nil {
		return nil, err
	}
	var out []finding.Finding
	for _, a := range resp.Addresses {
		// assoc'd to instance/ENI = in use
		if a.AssociationId != nil || a.NetworkInterfaceId != nil {
			continue
		}
		out = append(out, finding.Finding{
			Type:       s.Name(),
			Resource:   str(a.PublicIp),
			Region:     s.Region,
			MonthlyUSD: pricing.ElasticIPMonthly(s.Region),
			Detail:     "allocated Elastic IP associated with nothing",
			Action:     "release the address (aws ec2 release-address)",
			Severity:   finding.Low,
		})
	}
	return out, nil
}

// StaleSnapshotScanner finds own EBS snapshots older than MaxAge. Low severity —
// may be deliberate backups.
type StaleSnapshotScanner struct {
	Client EC2API
	Region string
	MaxAge time.Duration
}

func (s *StaleSnapshotScanner) Name() string { return "stale-snapshot" }

func (s *StaleSnapshotScanner) Scan(ctx context.Context) ([]finding.Finding, error) {
	maxAge := s.MaxAge
	if maxAge == 0 {
		maxAge = 90 * 24 * time.Hour
	}
	cutoff := Now().Add(-maxAge)

	var out []finding.Finding
	p := ec2.NewDescribeSnapshotsPaginator(s.Client, &ec2.DescribeSnapshotsInput{
		OwnerIds: []string{"self"}, // not public catalog
	})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, snap := range page.Snapshots {
			if snap.StartTime == nil || snap.StartTime.After(cutoff) {
				continue
			}
			ageDays := int(Now().Sub(*snap.StartTime).Hours() / 24)
			size := int(i32(snap.VolumeSize))
			out = append(out, finding.Finding{
				Type:       s.Name(),
				Resource:   str(snap.SnapshotId),
				Region:     s.Region,
				MonthlyUSD: pricing.SnapshotMonthly(size, s.Region),
				Detail:     fmt.Sprintf("%d GiB snapshot, %d days old", size, ageDays),
				Action:     "confirm it's not a needed backup, then deregister/delete",
				Severity:   finding.Low,
			})
		}
	}
	return out, nil
}
