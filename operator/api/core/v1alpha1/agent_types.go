// File: operator/api/core/v1alpha1/agent_types.go
// Purpose: Defines the Agent CRD schema for Kaigents.
// Product/business importance: Agents are the reusable execution units for teams and runs.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// AgentToolRef references a Tool resource by name.
type AgentToolRef struct {
	Name string `json:"name"`
}

// ModelCriteria defines selection filters for model resolution.
type ModelCriteria struct {
	ModelSizeClass    string               `json:"modelSizeClass,omitempty"`
	Capabilities      []ConnectorCapability `json:"capabilities,omitempty"`
	PreferLocal       *bool                `json:"isLocal,omitempty"`
	PreferredProvider string               `json:"preferredProvider,omitempty"`
}

// AgentSpec defines the desired state of an Agent.
type AgentSpec struct {
	Runtime            string         `json:"runtime,omitempty"`
	SystemPrompt       string         `json:"systemPrompt,omitempty"`
	Tools              []AgentToolRef `json:"tools,omitempty"`
	ModelEndpointRef   string         `json:"modelEndpointRef,omitempty"`
	ModelConnectorRef  string         `json:"modelConnectorRef,omitempty"`
	ModelSelection     *ModelCriteria `json:"modelSelection,omitempty"`
	ModelName          string         `json:"modelName,omitempty"`
	AllowedTools       []string       `json:"allowedTools,omitempty"`
	DefaultSkillRef    string         `json:"defaultSkillRef,omitempty"`
	Routing            *RoutingPolicy `json:"routing,omitempty"`
}

// RoutingPolicy defines compute resource preferences and constraints.
type RoutingPolicy struct {
	// ComputeResource indicates the preferred compute type (CPU, GPU, NPU).
	ComputeResource string `json:"computeResource,omitempty"`
	// NodeSelector defines labels that must be present on the node for execution.
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// ContextBudgetStrategy defines how to handle context overflow (Summarize, Truncate, Error).
	ContextBudgetStrategy string `json:"contextBudgetStrategy,omitempty"`
	// PreferredContextWindow is the target token budget for the model context.
	PreferredContextWindow int32 `json:"preferredContextWindow,omitempty"`
	// ShardMode specifies the prefill/decode disaggregation mode.
	// "auto" uses the available ModelShard, "combined" forces combined mode,
	// "disaggregated" forces prefill+decode split, "direct" bypasses shard routing.
	ShardMode string `json:"shardMode,omitempty"`
	// ShardRef references a ModelShard for disaggregated routing.
	ShardRef string `json:"shardRef,omitempty"`
	// DeploymentStrategy specifies how the agent is deployed.
	// "deployment" uses a standard Deployment (stateless).
	// "statefulset" uses a StatefulSet (persistent volume, stable identity).
	DeploymentStrategy string `json:"deploymentStrategy,omitempty"`
	// PersistentVolumeClaims lists PVCs to attach to stateful agent deployments.
	PersistentVolumeClaims []PersistentVolumeClaim `json:"persistentVolumeClaims,omitempty"`
}

// PersistentVolumeClaim defines a PVC for stateful agent deployments.
type PersistentVolumeClaim struct {
	// Name is the PVC name.
	Name string `json:"name"`
	// AccessMode is the Kubernetes access mode (ReadWriteOnce, ReadWriteMany, etc.).
	AccessMode string `json:"accessMode,omitempty"`
	// StorageRequest is the storage size (e.g., "10Gi").
	StorageRequest string `json:"storageRequest,omitempty"`
	// MountPath is where the volume is mounted in the agent container.
	MountPath string `json:"mountPath,omitempty"`
}

// ConditionType names for Kaigents resources.
type ConditionType string

const (
	// ConditionReady indicates the resource is ready for use.
	ConditionReady ConditionType = "Ready"
	// ConditionValidationFailed indicates the resource spec failed validation.
	ConditionValidationFailed ConditionType = "ValidationFailed"
	// ConditionReconcileError indicates an error during reconciliation.
	ConditionReconcileError ConditionType = "ReconcileError"
)

// Condition expresses the state of a resource at a point in time.
type Condition struct {
	// Type indicates the condition type.
	Type ConditionType `json:"type"`
	// Status indicates the condition status (True/False/Unknown).
	Status string `json:"status"`
	// LastTransitionTime is the last time this condition transitioned.
	LastTransitionTime string `json:"lastTransitionTime,omitempty"`
	// Reason is a machine-readable reason for the condition.
	Reason string `json:"reason,omitempty"`
	// Message is a human-readable message.
	Message string `json:"message,omitempty"`
}

// AgentStatus defines the observed state of an Agent.
type AgentStatus struct {
	ObservedGeneration int64       `json:"observedGeneration,omitempty"`
	Phase              string      `json:"phase,omitempty"`
	Conditions         []Condition `json:"conditions,omitempty"`
}

// Agent is the schema for Kaigents Agent resources.
type Agent struct {
	v1.TypeMeta   `json:",inline"`
	v1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AgentSpec   `json:"spec,omitempty"`
	Status AgentStatus `json:"status,omitempty"`
}

// AgentList contains a list of Agent resources.
type AgentList struct {
	v1.TypeMeta `json:",inline"`
	v1.ListMeta `json:"metadata,omitempty"`

	Items []Agent `json:"items"`
}

// DeepCopyObject copies the Agent for runtime.Object.
func (in *Agent) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(Agent)
	*out = *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	if in.Status.Conditions != nil {
		out.Status.Conditions = append([]Condition(nil), in.Status.Conditions...)
	}
	if in.Spec.Tools != nil {
		out.Spec.Tools = append([]AgentToolRef(nil), in.Spec.Tools...)
	}
	if in.Spec.AllowedTools != nil {
		out.Spec.AllowedTools = append([]string(nil), in.Spec.AllowedTools...)
	}
	if in.Spec.Routing != nil {
		out.Spec.Routing = &RoutingPolicy{
			ComputeResource:        in.Spec.Routing.ComputeResource,
			ContextBudgetStrategy:  in.Spec.Routing.ContextBudgetStrategy,
			PreferredContextWindow: in.Spec.Routing.PreferredContextWindow,
			ShardMode:              in.Spec.Routing.ShardMode,
			ShardRef:               in.Spec.Routing.ShardRef,
			DeploymentStrategy:     in.Spec.Routing.DeploymentStrategy,
		}
		if in.Spec.Routing.NodeSelector != nil {
			out.Spec.Routing.NodeSelector = make(map[string]string)
			for k, v := range in.Spec.Routing.NodeSelector {
				out.Spec.Routing.NodeSelector[k] = v
			}
		}
		if in.Spec.Routing.PersistentVolumeClaims != nil {
			out.Spec.Routing.PersistentVolumeClaims = make([]PersistentVolumeClaim, len(in.Spec.Routing.PersistentVolumeClaims))
			for i := range in.Spec.Routing.PersistentVolumeClaims {
				out.Spec.Routing.PersistentVolumeClaims[i] = in.Spec.Routing.PersistentVolumeClaims[i]
			}
		}
	}
	if in.Spec.ModelSelection != nil {
		out.Spec.ModelSelection = &ModelCriteria{
			ModelSizeClass:    in.Spec.ModelSelection.ModelSizeClass,
			PreferredProvider: in.Spec.ModelSelection.PreferredProvider,
		}
		if in.Spec.ModelSelection.Capabilities != nil {
			out.Spec.ModelSelection.Capabilities = append([]ConnectorCapability(nil), in.Spec.ModelSelection.Capabilities...)
		}
		if in.Spec.ModelSelection.PreferLocal != nil {
			val := *in.Spec.ModelSelection.PreferLocal
			out.Spec.ModelSelection.PreferLocal = &val
		}
	}
	return out
}

// DeepCopyObject copies the AgentList for runtime.Object.
func (in *AgentList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(AgentList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]Agent, len(in.Items))
		for i := range in.Items {
			out.Items[i] = *in.Items[i].DeepCopyObject().(*Agent)
		}
	}
	return out
}
