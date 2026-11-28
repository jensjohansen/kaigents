// File: operator/api/core/v1alpha1/modelpool_types.go
// Purpose: Defines the ModelPool CRD schema for Kaigents.
// Product/business importance: ModelPools provide a pool of available models
// with selection policies and automatic failover, abstracting model selection
// from individual Agents and Connectors.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// SelectionStrategy defines how models in a pool are chosen.
// +kubebuilder:validation:Enum=priority;load-balanced;round-robin;cost-optimized
type SelectionStrategy string

const (
	SelectionPriority      SelectionStrategy = "priority"
	SelectionLoadBalanced  SelectionStrategy = "load-balanced"
	SelectionRoundRobin    SelectionStrategy = "round-robin"
	SelectionCostOptimized SelectionStrategy = "cost-optimized"
)

// FallbackPolicy defines what happens when the selected model fails.
// +kubebuilder:validation:Enum=upgrade;retry;error
type FallbackPolicy string

const (
	FallbackUpgrade FallbackPolicy = "upgrade"
	FallbackRetry   FallbackPolicy = "retry"
	FallbackError   FallbackPolicy = "error"
)

// ModelPoolMember describes one model in the pool with its priority and endpoint.
type ModelPoolMember struct {
	// Name is the display name for this model (e.g., "qwen3.6-35b-mtp").
	Name string `json:"name"`
	// EndpointRef references a ModelEndpoint by name in the same namespace.
	EndpointRef string `json:"endpointRef"`
	// Priority determines selection order when strategy is "priority".
	// Lower numbers have higher priority.
	Priority int32 `json:"priority"`
}

// ModelPoolSpec defines the desired state of a ModelPool.
type ModelPoolSpec struct {
	// Members lists the available models in this pool.
	Members []ModelPoolMember `json:"members"`
	// SelectionPolicy determines how the platform chooses a model from the pool.
	SelectionPolicy ModelPoolSelectionPolicy `json:"selectionPolicy"`
}

// ModelPoolSelectionPolicy defines model selection and failover behavior.
type ModelPoolSelectionPolicy struct {
	// Strategy determines how models are chosen from the pool.
	// "priority" selects the lowest-priority number first.
	// "load-balanced" distributes requests across members proportionally.
	// "round-robin" cycles through members in definition order.
	// "cost-optimized" selects the member with the lowest cost metric.
	Strategy SelectionStrategy `json:"strategy"`
	// Fallback defines behavior when the selected model returns an error.
	// "upgrade" tries the next lower-priority model.
	// "retry" retries the same model.
	// "error" returns an error immediately.
	Fallback FallbackPolicy `json:"fallback"`
}

// ModelPoolStatus defines the observed state of a ModelPool.
type ModelPoolStatus struct {
	ObservedGeneration int64       `json:"observedGeneration,omitempty"`
	Phase              string      `json:"phase,omitempty"`
	AvailableCount     int32       `json:"availableCount,omitempty"`
	Conditions         []Condition `json:"conditions,omitempty"`
}

// ModelPool is the schema for Kaigents ModelPool resources.
type ModelPool struct {
	v1.TypeMeta   `json:",inline"`
	v1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ModelPoolSpec   `json:"spec,omitempty"`
	Status ModelPoolStatus `json:"status,omitempty"`
}

// ModelPoolList contains a list of ModelPool resources.
type ModelPoolList struct {
	v1.TypeMeta `json:",inline"`
	v1.ListMeta `json:"metadata,omitempty"`

	Items []ModelPool `json:"items"`
}

// DeepCopyObject copies the ModelPool for runtime.Object.
func (in *ModelPool) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ModelPool)
	*out = *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	if in.Status.Conditions != nil {
		out.Status.Conditions = append([]Condition(nil), in.Status.Conditions...)
	}
	return out
}

// DeepCopyObject copies the ModelPoolList for runtime.Object.
func (in *ModelPoolList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ModelPoolList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]ModelPool, len(in.Items))
		for i := range in.Items {
			out.Items[i] = *in.Items[i].DeepCopyObject().(*ModelPool)
		}
	}
	return out
}
