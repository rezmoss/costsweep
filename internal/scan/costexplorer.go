package scan

import (
	"context"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	cetypes "github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
	"github.com/rezmoss/costsweep/internal/finding"
)

// RightsizingScanner surfaces CE's TERMINATE/MODIFY recs. Prices nothing —
// passes AWS's saving estimate through.
type RightsizingScanner struct {
	Client CostExplorerAPI
}

func (s *RightsizingScanner) Name() string { return "rightsizing" }

func (s *RightsizingScanner) Scan(ctx context.Context) ([]finding.Finding, error) {
	var out []finding.Finding
	var token *string
	for {
		resp, err := s.Client.GetRightsizingRecommendation(ctx, &costexplorer.GetRightsizingRecommendationInput{
			Service:       aws.String("AmazonEC2"),
			NextPageToken: token,
		})
		if err != nil {
			return nil, err
		}
		for _, rec := range resp.RightsizingRecommendations {
			out = append(out, recToFinding(rec))
		}
		if resp.NextPageToken == nil || *resp.NextPageToken == "" {
			break
		}
		token = resp.NextPageToken
	}
	return out, nil
}

// recToFinding flattens a rec. Savings field differs per rec type.
func recToFinding(rec cetypes.RightsizingRecommendation) finding.Finding {
	resource := "unknown-instance"
	if rec.CurrentInstance != nil && rec.CurrentInstance.ResourceId != nil {
		resource = *rec.CurrentInstance.ResourceId
	}

	switch rec.RightsizingType {
	case cetypes.RightsizingTypeTerminate:
		var savings float64
		if d := rec.TerminateRecommendationDetail; d != nil {
			savings = parseUSD(d.EstimatedMonthlySavings)
		}
		return finding.Finding{
			Type:       "rightsizing-terminate",
			Resource:   resource,
			MonthlyUSD: savings,
			Detail:     "Cost Explorer flags this instance as idle (terminate candidate)",
			Action:     "confirm it's unused, then terminate",
			Severity:   finding.High,
		}
	default: // MODIFY
		var savings float64
		if d := rec.ModifyRecommendationDetail; d != nil && len(d.TargetInstances) > 0 {
			savings = parseUSD(d.TargetInstances[0].EstimatedMonthlySavings)
		}
		return finding.Finding{
			Type:       "rightsizing-modify",
			Resource:   resource,
			MonthlyUSD: savings,
			Detail:     "Cost Explorer recommends a smaller instance type",
			Action:     "downsize to the recommended type after a load check",
			Severity:   finding.Medium,
		}
	}
}

// parseUSD parses CE's string money. Blank/bad -> 0 (rec still surfaces).
func parseUSD(p *string) float64 {
	if p == nil {
		return 0
	}
	v, err := strconv.ParseFloat(*p, 64)
	if err != nil {
		return 0
	}
	return v
}
