package core

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/support"
	"github.com/aws/aws-sdk-go-v2/service/support/types"
	"github.com/prometheus/client_golang/prometheus"
)

// SupportAPI defines the subset of AWS Support client operations used by this exporter.
type SupportAPI interface {
	RefreshTrustedAdvisorCheck(ctx context.Context, params *support.RefreshTrustedAdvisorCheckInput, optFns ...func(*support.Options)) (*support.RefreshTrustedAdvisorCheckOutput, error)
	DescribeTrustedAdvisorCheckResult(ctx context.Context, params *support.DescribeTrustedAdvisorCheckResultInput, optFns ...func(*support.Options)) (*support.DescribeTrustedAdvisorCheckResultOutput, error)
}

// SupportClientImpl ...
type SupportClientImpl struct {
	SupportClient SupportAPI
}

// SupportClient ...
type SupportClient interface {
	RequestServiceLimitsRefreshLoop()
	DescribeServiceLimitsCheckResult(checkID string) (*types.TrustedAdvisorCheckResult, error)
}

// SupportExporter ...
type SupportExporter struct {
	supportClient SupportClient
	metricsRegion string
	metricsUsed   map[string]*prometheus.Desc
	metricsLimit  map[string]*prometheus.Desc
}
