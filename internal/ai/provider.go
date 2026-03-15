package ai

import "github.com/sanjbh/kube-scaler/internal/metrics"

type AnalysisResult struct {
	NewReplicaCount int32
	Reasoning       string
}
type Provider interface {
	Analyze(deploymentMetrics *metrics.DeploymentMetrics) (*AnalysisResult, error)
}
