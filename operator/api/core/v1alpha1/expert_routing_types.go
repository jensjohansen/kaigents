// File: operator/api/core/v1alpha1/expert_routing_types.go
// Purpose: Defines the ExpertRouter CRD for MoE expert routing.
// Product/business importance: Enables routing requests to the right model expert
// based on task type, capability requirements, and context.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ExpertMatch defines how an expert matches a request.
type ExpertMatch struct {
	// ExpertRef references an Agent or ModelEndpoint that serves as this expert.
	ExpertRef string `json:"expertRef"`
	// Capabilities lists the capabilities this expert handles.
	Capabilities []string `json:"capabilities,omitempty"`
	// Priority determines match order among experts with overlapping capabilities.
	Priority int32 `json:"priority,omitempty"`
	// MaxRequests is the maximum concurrent requests this expert handles.
	MaxRequests int32 `json:"maxRequests,omitempty"`
}

// ExpertRouterSpec defines the desired state of an ExpertRouter.
type ExpertRouterSpec struct {
	// Experts lists the available model experts and their matching criteria.
	Experts []ExpertMatch `json:"experts"`
	// DefaultExpert is used when no expert matches the request capabilities.
	DefaultExpert string `json:"defaultExpert,omitempty"`
	// FallbackPolicy defines behavior when no expert is available.
	// "error" returns an error, "retry" retries after a delay, "default" uses DefaultExpert.
	FallbackPolicy string `json:"fallbackPolicy,omitempty"`
}

// ExpertRouterStatus defines the observed state of an ExpertRouter.
type ExpertRouterStatus struct {
	ObservedGeneration int64       `json:"observedGeneration,omitempty"`
	Phase              string      `json:"phase,omitempty"`
	ActiveExperts      int32       `json:"activeExperts,omitempty"`
	Conditions         []Condition `json:"conditions,omitempty"`
}

// ExpertRouter is the schema for Kaigents ExpertRouter resources.
type ExpertRouter struct {
	v1.TypeMeta   `json:",inline"`
	v1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ExpertRouterSpec   `json:"spec,omitempty"`
	Status ExpertRouterStatus `json:"status,omitempty"`
}

// ExpertRouterList contains a list of ExpertRouter resources.
type ExpertRouterList struct {
	v1.TypeMeta `json:",inline"`
	v1.ListMeta `json:"metadata,omitempty"`

	Items []ExpertRouter `json:"items"`
}

// DeepCopyObject copies the ExpertRouter for runtime.Object.
func (in *ExpertRouter) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ExpertRouter)
	*out = *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	if in.Status.Conditions != nil {
		out.Status.Conditions = append([]Condition(nil), in.Status.Conditions...)
	}
	if in.Spec.Experts != nil {
		out.Spec.Experts = make([]ExpertMatch, len(in.Spec.Experts))
		for i := range in.Spec.Experts {
			out.Spec.Experts[i] = ExpertMatch{
				ExpertRef:    in.Spec.Experts[i].ExpertRef,
				MaxRequests:  in.Spec.Experts[i].MaxRequests,
				Priority:     in.Spec.Experts[i].Priority,
			}
			if in.Spec.Experts[i].Capabilities != nil {
				out.Spec.Experts[i].Capabilities = append([]string(nil), in.Spec.Experts[i].Capabilities...)
			}
		}
	}
	return out
}

// DeepCopyObject copies the ExpertRouterList for runtime.Object.
func (in *ExpertRouterList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ExpertRouterList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]ExpertRouter, len(in.Items))
		for i := range in.Items {
			out.Items[i] = *in.Items[i].DeepCopyObject().(*ExpertRouter)
		}
	}
	return out
}
