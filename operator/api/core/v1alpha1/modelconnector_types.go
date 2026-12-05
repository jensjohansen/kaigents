// File: operator/api/core/v1alpha1/modelconnector_types.go
// Purpose: Defines the ModelConnector CRD schema for Kaigents.
// Product/business importance: ModelConnectors provide an indirection layer
// between Agents and ModelEndpoints, enabling safe model upgrades without
// updating individual Agent references.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ConnectorCapability describes a capability the models in this connector support.
// +kubebuilder:validation:Enum=reasoning;tool-use;vision;coding;general
type ConnectorCapability string

const (
	CapabilityReasoning ConnectorCapability = "reasoning"
	CapabilityToolUse   ConnectorCapability = "tool-use"
	CapabilityVision    ConnectorCapability = "vision"
	CapabilityCoding    ConnectorCapability = "coding"
	CapabilityGeneral   ConnectorCapability = "general"
)

// ConnectorSelectionCriteria defines the selection filters for this connector.
type ConnectorSelectionCriteria struct {
	// ModelSizeClass is the preferred model parameter range (e.g., "4B", "7B", "27B", "35B", "40B+").
	ModelSizeClass string `json:"modelSizeClass,omitempty"`
	// Capabilities lists capabilities the selected model must support.
	Capabilities []ConnectorCapability `json:"capabilities,omitempty"`
	// IsLocal indicates whether the model must run on local/on-prem hardware.
	IsLocal *bool `json:"isLocal,omitempty"`
	// PreferredProvider restricts selection to a specific inference provider.
	PreferredProvider string `json:"preferredProvider,omitempty"`
}

// ModelConnectorSpec defines the desired state of a ModelConnector.
type ModelConnectorSpec struct {
	// Name is the human-readable identifier for the connector (e.g., "reasoning-35b-class").
	Name string `json:"name,omitempty"`
	// Description is a human-readable summary (max 500 characters).
	Description string `json:"description,omitempty"`
	// Criteria are the selection filters that determine which ModelEndpoints qualify for this connector.
	Criteria ConnectorSelectionCriteria `json:"criteria"`
	// ModelPoolRef references a ModelPool that supplies concrete endpoints to this connector.
	// When set, the connector resolves to models from the pool instead of individual endpoints.
	ModelPoolRef string `json:"modelPoolRef,omitempty"`
	// EndpointRefs lists ModelEndpoint names that feed into this connector (used when ModelPoolRef is empty).
	EndpointRefs []string `json:"endpointRefs,omitempty"`
	// Priority determines resolution order when multiple connectors match an Agent's criteria.
	// Lower numbers have higher priority.
	Priority int32 `json:"priority,omitempty"`
}

// ModelConnectorStatus defines the observed state of a ModelConnector.
type ModelConnectorStatus struct {
	ObservedGeneration int64       `json:"observedGeneration,omitempty"`
	Phase              string      `json:"phase,omitempty"`
	AvailableEndpoints int32       `json:"availableEndpoints,omitempty"`
	Conditions         []Condition `json:"conditions,omitempty"`
}

// ModelConnector is the schema for Kaigents ModelConnector resources.
type ModelConnector struct {
	v1.TypeMeta   `json:",inline"`
	v1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ModelConnectorSpec   `json:"spec,omitempty"`
	Status ModelConnectorStatus `json:"status,omitempty"`
}

// ModelConnectorList contains a list of ModelConnector resources.
type ModelConnectorList struct {
	v1.TypeMeta `json:",inline"`
	v1.ListMeta `json:"metadata,omitempty"`

	Items []ModelConnector `json:"items"`
}

// DeepCopyObject copies the ModelConnector for runtime.Object.
func (in *ModelConnector) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ModelConnector)
	*out = *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	if in.Status.Conditions != nil {
		out.Status.Conditions = append([]Condition(nil), in.Status.Conditions...)
	}
	return out
}

// DeepCopyObject copies the ModelConnectorList for runtime.Object.
func (in *ModelConnectorList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(ModelConnectorList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]ModelConnector, len(in.Items))
		for i := range in.Items {
			out.Items[i] = *in.Items[i].DeepCopyObject().(*ModelConnector)
		}
	}
	return out
}
