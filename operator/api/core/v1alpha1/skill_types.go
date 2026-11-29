// File: operator/api/core/v1alpha1/skill_types.go
// Purpose: Defines the Skill CRD schema for Kaigents.
// Product/business importance: Skills are the process-adherence layer that makes local models viable for complex tasks.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// SkillQualityGate declares an automated check that validates skill output post-execution.
type SkillQualityGate struct {
	// Name is the human-readable identifier for the gate.
	Name string `json:"name"`
	// Check is the expression or rule that the runner evaluates.
	Check string `json:"check"`
}

// SkillSpec defines the desired state of a Skill.
type SkillSpec struct {
	// Name is the kebab-case slug identifying the skill (e.g., kai-research).
	Name string `json:"name,omitempty"`
	// Description is a human-readable summary (max 250 characters).
	Description string `json:"description,omitempty"`
	// Body is the methodology instruction text (max 8000 bytes / 200 lines).
	Body string `json:"body,omitempty"`
	// Triggers are phrases or conditions indicating when the skill applies.
	Triggers []string `json:"triggers,omitempty"`
	// ModelClass is the preferred model class: reasoning, coding, or general.
	ModelClass string `json:"modelClass,omitempty"`
	// RequiredTools lists MCP tool names the skill expects to be available.
	RequiredTools []string `json:"requiredTools,omitempty"`
	// ContextBudget is the max tokens the skill body should consume in context.
	ContextBudget int32 `json:"contextBudget,omitempty"`
	// QualityGates are automated checks declared by the skill, checked post-execution.
	QualityGates []SkillQualityGate `json:"qualityGates,omitempty"`
	// References are optional routed detail documents loaded on demand by the Context Manager.
	References map[string]string `json:"references,omitempty"`
	// CredentialSecretRefs names Kubernetes Secrets (same namespace) whose keys are injected as
	// env vars into the runner Job when this skill executes. Scopes credential access to only the
	// skills/gigs that declare a need for them, instead of a global operator-wide passthrough.
	CredentialSecretRefs []string `json:"credentialSecretRefs,omitempty"`
}

// SkillStatus defines the observed state of a Skill.
type SkillStatus struct {
	ObservedGeneration int64       `json:"observedGeneration,omitempty"`
	Phase              string      `json:"phase,omitempty"`
	Conditions         []Condition `json:"conditions,omitempty"`
}

// Skill is the schema for Kaigents Skill resources.
type Skill struct {
	v1.TypeMeta   `json:",inline"`
	v1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SkillSpec   `json:"spec,omitempty"`
	Status SkillStatus `json:"status,omitempty"`
}

// SkillList contains a list of Skill resources.
type SkillList struct {
	v1.TypeMeta `json:",inline"`
	v1.ListMeta `json:"metadata,omitempty"`

	Items []Skill `json:"items"`
}

// DeepCopyObject copies the Skill for runtime.Object.
func (in *Skill) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(Skill)
	*out = *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	if in.Status.Conditions != nil {
		out.Status.Conditions = append([]Condition(nil), in.Status.Conditions...)
	}
	if in.Spec.Triggers != nil {
		out.Spec.Triggers = append([]string(nil), in.Spec.Triggers...)
	}
	if in.Spec.RequiredTools != nil {
		out.Spec.RequiredTools = append([]string(nil), in.Spec.RequiredTools...)
	}
	if in.Spec.QualityGates != nil {
		out.Spec.QualityGates = append([]SkillQualityGate(nil), in.Spec.QualityGates...)
	}
	if in.Spec.References != nil {
		out.Spec.References = make(map[string]string)
		for k, v := range in.Spec.References {
			out.Spec.References[k] = v
		}
	}
	if in.Spec.CredentialSecretRefs != nil {
		out.Spec.CredentialSecretRefs = append([]string(nil), in.Spec.CredentialSecretRefs...)
	}
	return out
}

// DeepCopyObject copies the SkillList for runtime.Object.
func (in *SkillList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(SkillList)
	*out = *in
	if in.Items != nil {
		out.Items = make([]Skill, len(in.Items))
		for i := range in.Items {
			out.Items[i] = *in.Items[i].DeepCopyObject().(*Skill)
		}
	}
	return out
}
