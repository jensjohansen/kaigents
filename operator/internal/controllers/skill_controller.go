// File: operator/internal/controllers/skill_controller.go
// Purpose: Reconciles Skill resources, validates content, and updates readiness status.
// Product/business importance: ensures skill methodology meets size and format constraints for local models.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package controllers

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	corev1alpha1 "github.com/jensjohansen/kaigents/operator/api/core/v1alpha1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	maxSkillBodyBytes = 8000
	maxSkillBodyLines = 200
	maxSkillDescChars = 250
)

var kebabCaseRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var validModelClasses = map[string]bool{
	"reasoning": true,
	"coding":    true,
	"general":   true,
}

// SkillReconciler reconciles Skill resources.
type SkillReconciler struct {
	Client client.Client
}

// validateSkill checks skill content against platform constraints.
func validateSkill(spec *corev1alpha1.SkillSpec) error {
	if spec.Name == "" {
		return fmt.Errorf("skill spec.name is required")
	}
	if !kebabCaseRE.MatchString(spec.Name) {
		return fmt.Errorf("skill spec.name %q must be kebab-case (lowercase, hyphen-separated)", spec.Name)
	}
	if len(spec.Description) > maxSkillDescChars {
		return fmt.Errorf("skill spec.description exceeds max %d characters", maxSkillDescChars)
	}
	if len(spec.Body) > maxSkillBodyBytes {
		return fmt.Errorf("skill spec.body exceeds max %d bytes", maxSkillBodyBytes)
	}
	bodyLines := strings.Count(spec.Body, "\n") + 1
	if bodyLines > maxSkillBodyLines {
		return fmt.Errorf("skill spec.body exceeds max %d lines (got %d)", maxSkillBodyLines, bodyLines)
	}
	if spec.ModelClass != "" && !validModelClasses[spec.ModelClass] {
		return fmt.Errorf("skill spec.modelClass %q is not recognized (valid: reasoning, coding, general)", spec.ModelClass)
	}
	for i, gate := range spec.QualityGates {
		if gate.Name == "" {
			return fmt.Errorf("skill qualityGates[%d].name is required", i)
		}
		if gate.Check == "" {
			return fmt.Errorf("skill qualityGates[%d].check is required", i)
		}
	}
	return nil
}

// Reconcile validates the skill content and updates status to Ready or ValidationFailed.
func (r *SkillReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	skill := &corev1alpha1.Skill{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: req.Name, Namespace: req.Namespace}, skill); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if err := validateSkill(&skill.Spec); err != nil {
		skill.Status.ObservedGeneration = skill.GetGeneration()
		skill.Status.Phase = "ValidationFailed"
		skill.Status.Conditions = []corev1alpha1.Condition{
			{
				Type:               corev1alpha1.ConditionValidationFailed,
				Status:             "True",
				LastTransitionTime: time.Now().Format(time.RFC3339),
				Reason:             "ValidationFailed",
				Message:            err.Error(),
			},
		}
		_ = r.Client.Status().Update(ctx, skill)
		return ctrl.Result{}, nil
	}

	skill.Status.ObservedGeneration = skill.GetGeneration()
	skill.Status.Phase = "Ready"
	skill.Status.Conditions = []corev1alpha1.Condition{
		{
			Type:               corev1alpha1.ConditionReady,
			Status:             "True",
			LastTransitionTime: time.Now().Format(time.RFC3339),
			Reason:             "Reconciled",
			Message:            "Skill is valid and ready",
		},
	}
	if err := r.Client.Status().Update(ctx, skill); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

// SetupWithManager registers the reconciler with the controller manager.
func (r *SkillReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&corev1alpha1.Skill{}).Complete(r)
}
