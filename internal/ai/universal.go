package ai

import (
	"github.com/sanjbh/kube-scaler/internal/metrics"
	"github.com/sashabaranov/go-openai"
)

type UniversalProvider struct {
	client *openai.Client
	model  string
	prompt string
}

func NewUniversalProvider(apiKey, baseUrl string) Provider {
	config := openai.DefaultConfig(apiKey)

	if baseUrl != "" {
		config.BaseURL = baseUrl
	}

	client := openai.NewClientWithConfig(config)
	model := "text-davinci-003"
	prompt := "You are a kubernetes autoscaler. Given the metrics for a deployment, decide if you should scale it. You should provide a new replica count, and a reasoning for why you made that decision."

	return &UniversalProvider{
		client: client,
		model:  model,
		prompt: prompt,
	}
}

func (p *UniversalProvider) Analyze(deploymentMetrics *metrics.DeploymentMetrics) (*AnalysisResult, error) {
	return nil, nil
}
