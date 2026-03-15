package metrics

import (
	"context"
	"fmt"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/metrics/pkg/client/clientset/versioned"
)

type PodMetrics struct {
	Cpu float64
	Mem float64
}

type DeploymentMetrics struct {
	AvgCpu   float64
	AvgMem   float64
	PeakCpu  float64
	PodCount int
}

type Fetcher interface {
	Fetch(namespace, name string) (*PodMetrics, error)
}

type MetricsFetcher struct {
	metricsClient versioned.Interface
}

func NewMetricsFetcher(metricsClient versioned.Interface) *MetricsFetcher {
	return &MetricsFetcher{
		metricsClient: metricsClient,
	}
}

func (f *MetricsFetcher) Fetch(ctx context.Context, namespace, name string) (
	*DeploymentMetrics, error) {
	labelSelector := fmt.Sprintf("app=%s", name)

	metrics, err := f.metricsClient.
		MetricsV1beta1().
		PodMetricses(namespace).
		List(ctx, v1.ListOptions{
			LabelSelector: labelSelector,
		})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch metrics for %s: %w", name, err)
	}

	if len(metrics.Items) == 0 {
		return nil, fmt.Errorf("no metrics found for %s", name)
	}

	var totalCpu, totalMem, peakCpu float64
	podCount := len(metrics.Items)

	for _, pod := range metrics.Items {
		var podCpu, podMem float64

		for _, container := range pod.Containers {
			podCpu += container.Usage.Cpu().AsApproximateFloat64()
			podMem += container.Usage.Memory().AsApproximateFloat64()
		}

		totalCpu += podCpu
		totalMem += podMem

		peakCpu = max(peakCpu, podCpu)
	}

	return &DeploymentMetrics{
		AvgCpu:   totalCpu / float64(podCount),
		AvgMem:   totalMem / float64(podCount),
		PeakCpu:  peakCpu,
		PodCount: podCount,
	}, nil

}
