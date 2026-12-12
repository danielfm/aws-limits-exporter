package core

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/support"
	"github.com/aws/aws-sdk-go-v2/service/support/types"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

type fakeSupportAPI struct {
	describeFn func(ctx context.Context, params *support.DescribeTrustedAdvisorCheckResultInput) (*support.DescribeTrustedAdvisorCheckResultOutput, error)
}

func (f *fakeSupportAPI) RefreshTrustedAdvisorCheck(ctx context.Context, params *support.RefreshTrustedAdvisorCheckInput, optFns ...func(*support.Options)) (*support.RefreshTrustedAdvisorCheckOutput, error) {
	return &support.RefreshTrustedAdvisorCheckOutput{}, nil
}

func (f *fakeSupportAPI) DescribeTrustedAdvisorCheckResult(ctx context.Context, params *support.DescribeTrustedAdvisorCheckResultInput, optFns ...func(*support.Options)) (*support.DescribeTrustedAdvisorCheckResultOutput, error) {
	return f.describeFn(ctx, params)
}

type fakeSupportClient struct {
	results map[string]*types.TrustedAdvisorCheckResult
	err     error
}

func (f *fakeSupportClient) RequestServiceLimitsRefreshLoop() {}

func (f *fakeSupportClient) DescribeServiceLimitsCheckResult(checkID string) (*types.TrustedAdvisorCheckResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.results[checkID], nil
}

func TestIsValidRegionName(t *testing.T) {
	cases := []struct {
		region string
		want   bool
	}{
		{"", true},
		{"us-east-1", true},
		{"ap-southeast-5", true},
		{"us-gov-west-1", true},
		{"cn-northwest-1", true},
		{"us-isob-east-1", true},
		{"invalid", false},
		{"US-EAST-1", false},
		{"us_east_1", false},
		{"us-east-", false},
	}

	for _, tc := range cases {
		if got := isValidRegionName(tc.region); got != tc.want {
			t.Errorf("isValidRegionName(%q) = %v, want %v", tc.region, got, tc.want)
		}
	}
}

func TestSupportClientImplDescribeServiceLimitsCheckResult(t *testing.T) {
	wantRes := &types.TrustedAdvisorCheckResult{CheckId: aws.String("fW7HH0l7J9")}
	client := &SupportClientImpl{
		SupportClient: &fakeSupportAPI{
			describeFn: func(ctx context.Context, params *support.DescribeTrustedAdvisorCheckResultInput) (*support.DescribeTrustedAdvisorCheckResultOutput, error) {
				if aws.ToString(params.CheckId) != "fW7HH0l7J9" {
					t.Fatalf("unexpected checkID: %q", aws.ToString(params.CheckId))
				}
				return &support.DescribeTrustedAdvisorCheckResultOutput{Result: wantRes}, nil
			},
		},
	}

	got, err := client.DescribeServiceLimitsCheckResult("fW7HH0l7J9")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != wantRes {
		t.Fatalf("got %v, want %v", got, wantRes)
	}

	wantErr := errors.New("boom")
	errClient := &SupportClientImpl{
		SupportClient: &fakeSupportAPI{
			describeFn: func(ctx context.Context, params *support.DescribeTrustedAdvisorCheckResultInput) (*support.DescribeTrustedAdvisorCheckResultOutput, error) {
				return nil, wantErr
			},
		},
	}
	if _, err := errClient.DescribeServiceLimitsCheckResult("fW7HH0l7J9"); !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want %v", err, wantErr)
	}
}

func TestSupportExporterDescribeAndCollect(t *testing.T) {
	exporter := &SupportExporter{
		supportClient: &fakeSupportClient{
			results: map[string]*types.TrustedAdvisorCheckResult{
				checkIDs[0]: {
					FlaggedResources: []types.TrustedAdvisorResourceDetail{
						{
							ResourceId: aws.String("res-us-east-1"),
							Metadata: []*string{
								aws.String("us-east-1"),
								aws.String("VPC"),
								aws.String("VPCs"),
								aws.String("5"),
								aws.String("2"),
							},
						},
						{
							ResourceId: aws.String("res-eu-west-1"),
							Metadata: []*string{
								aws.String("eu-west-1"),
								aws.String("VPC"),
								aws.String("VPCs"),
								aws.String("5"),
								aws.String("1"),
							},
						},
						{
							ResourceId: aws.String("res-short-meta"),
							Metadata:   []*string{aws.String("us-east-1")},
						},
					},
				},
			},
		},
		metricsRegion: "us-east-1",
		metricsUsed:   map[string]*prometheus.Desc{},
		metricsLimit:  map[string]*prometheus.Desc{},
	}

	descCh := make(chan *prometheus.Desc, 10)
	exporter.Describe(descCh)
	close(descCh)

	var descs []*prometheus.Desc
	for d := range descCh {
		descs = append(descs, d)
	}
	if len(descs) != 2 {
		t.Fatalf("got %d descriptors, want 2", len(descs))
	}

	metricCh := make(chan prometheus.Metric, 10)
	exporter.Collect(metricCh)
	close(metricCh)

	values := map[string]float64{}
	for m := range metricCh {
		var pb dto.Metric
		if err := m.Write(&pb); err != nil {
			t.Fatalf("failed to write metric: %v", err)
		}
		values[m.Desc().String()] = pb.GetGauge().GetValue()
	}
	if len(values) != 2 {
		t.Fatalf("got %d metrics, want 2", len(values))
	}

	limitDesc := exporter.metricsLimit["res-us-east-1"].String()
	usedDesc := exporter.metricsUsed["res-us-east-1"].String()
	if values[limitDesc] != 5 {
		t.Errorf("limit gauge = %v, want 5", values[limitDesc])
	}
	if values[usedDesc] != 2 {
		t.Errorf("used gauge = %v, want 2", values[usedDesc])
	}
}
