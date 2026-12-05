// File: operator/api/core/v1alpha1/modelshard_types.go
// Purpose: Defines the ModelShard CRD for prefill/decode disaggregation.
// Product/business importance: Enables splitting model serving across nodes
// optimized for different phases of inference (prefill on fast-CPU, decode on GPU).
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ShardRole defines the role of a node in a disaggregated model deployment.
// +kubebuilder:validation:Enum=prefill;decode;combined
type ShardRole string

const (
	ShardRolePrefill ShardRole = "prefill"
	ShardRoleDecode  ShardRole = "decode"
	ShardRoleCombined ShardRole = "combined"
)

// ShardMember defines a node or node group for a shard role.
type ShardMember struct {
	// Name is a human-readable identifier for this shard member.
	Name string `json:"name"`
	// NodeSelector matches nodes for this shard member.
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// Replicas is the number of parallel instances for this role.
	Replicas int32 `json:"replicas,omitempty"`
}

// ModelShardSpec defines the desired state of a ModelShard.
type ModelShardSpec struct {
	// ModelEndpointRef references the ModelEndpoint that hosts the base model.
	ModelEndpointRef string `json:"modelEndpointRef,omitempty"`
	// Prefill defines the prefill phase deployment configuration.
	Prefill *ShardMember `json:"prefill,omitempty"`
	// Decode defines the decode phase deployment configuration.
	Decode *ShardMember `json:"decode,omitempty"`
	// Combined defines a fallback configuration where both phases run on the same node.
	Combined *ShardMember `json:"combined,omitempty"`
	// RoutingPolicy defines how requests are routed between prefill and decode.
	// "pipeline" routes each request through prefill then decode.
	// "split" routes different requests independently to prefill or decode.
	// "fallback" routes everything to combined when prefill/decode are unavailable.
	RoutingPolicy string `json:"routingPolicy,omitempty"`
}

// ModelShardStatus defines the observed state of a ModelShard.
type ModelShardStatus struct {
	ObservedGeneration int64       `json:"observedGeneration,omitempty"`
	Phase              string      `json:"phase,omitempty"`
	ActiveShards       int32       `json:"activeShards,omitempty"`
	Conditions         []Condition `json:"conditions,omitempty"`
}

// ModelShard is the schema for Kaigents ModelShard resources.
type ModelShard struct {
	v1.TypeMeta   `json:",inline"`
	v1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ModelShardSpec   `json:"spec,omitempty"`
	Status ModelShardStatus `json:"status,omitempty"`
}

// ModelShardList contains a list of ModelShard resources.
type ModelShardList struct {
	v1.TypeMeta `json:",inline"`
	v1.ListMeta `json:"metadata,omitempty"`

	Items []ModelShard `json:"items"`
}

// DeepCopyObject copies the ModelShard for runtime.Object.
func (in *ModelShard) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ModelShard)
	*out = *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	if in.Status.Conditions != nil {
		out.Status.Conditions = append([]Condition(nil), in.Status.Conditions...)
	}
	if in.Spec.Prefill != nil {
		out.Spec.Prefill = &ShardMember{
			Name:         in.Spec.Prefill.Name,
			Replicas:     in.Spec.Prefill.Replicas,
		}
		if in.Spec.Prefill.NodeSelector != nil {
			out.Spec.Prefill.NodeSelector = make(map[string]string)
			for k, v := range in.Spec.Prefill.NodeSelector {
				out.Spec.Prefill.NodeSelector[k] = v
			}
		}
	}
	if in.Spec.Decode != nil {
		out.Spec.Decode = &ShardMember{
			Name:         in.Spec.Decode.Name,
			Replicas:     in.Spec.Decode.Replicas,
		}
		if in.Spec.Decode.NodeSelector != nil {
			out.Spec.Decode.NodeSelector = make(map[string]string)
			for k, v := range in.Spec.Decode.NodeSelector {
				out.Spec.Decode.NodeSelector[k] = v
			}
		}
	}
	if in.Spec.Combined != nil {
		out.Spec.Combined = &ShardMember{
			Name:         in.Spec.Combined.Name,
			Replicas:     in.Spec.Combined.Replicas,
		}
		if in.Spec.Combined.NodeSelector != nil {
			out.Spec.Combined.NodeSelector = make(map[string]string)
			for k, v := range in.Spec.Combined.NodeSelector {
				out.Spec.Combined.NodeSelector[k] = v
			}
		}
	}
	return out
}

// DeepCopyObject copies the ModelShardList for runtime.Object.
func (in *ModelShardList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ModelShardList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]ModelShard, len(in.Items))
		for i := range in.Items {
			out.Items[i] = *in.Items[i].DeepCopyObject().(*ModelShard)
		}
	}
	return out
}
