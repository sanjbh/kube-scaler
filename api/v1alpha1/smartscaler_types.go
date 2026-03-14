// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
x
package v1alpha1

import (
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type SmartScalerSpec struct {
	TargetRef   autoscalingv2.CrossVersionObjectReference `json:"targetRef"`
	MinReplicas *int32                                    `json:"minReplicas,omitempty"`
	MaxReplicas int32                                     `json:"maxReplicas"`

	TargetMetrics   []autoscalingv2.MetricSpec `json:"targetMetrics"`
	MetricThreshold []autoscalingv2.MetricSpec `json:"metricThreshold"`
}

type SmartScalerStatus struct {
	CurrentReplicas  int32              `json:"currentReplicas"`
	LastAnalysisTime metav1.Time        `json:"lastAnalysisTime"`
	Reasoning        string             `json:"reasoning"`
	Conditions       []metav1.Condition `json:"conditions,omitempty"`
}

type SmartScaler struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SmartScalerSpec   `json:"spec,omitempty"`
	Status SmartScalerStatus `json:"status,omitempty"`
}

type SmartScalerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SmartScaler `json:"items"`
}
