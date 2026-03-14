package metrics

import "k8s.io/metrics/pkg/client/clientset/versioned"

type PodMetrics struct {
	Cpu float64
	Mem float64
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
