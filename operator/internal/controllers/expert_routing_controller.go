// File: operator/internal/controllers/expert_routing_controller.go
// Purpose: Reconciles ExpertRouter resources and provides expert selection.
// Product/business importance: enables MoE-style request routing to model experts.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package controllers

import (
	"context"
	"fmt"

	corev1alpha1 "github.com/jensjohansen/kaigents/operator/api/core/v1alpha1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// ExpertRouterReconciler reconciles ExpertRouter resources.
type ExpertRouterReconciler struct {
	Client client.Client
}

// Reconcile validates experts and updates availability status.
func (r *ExpertRouterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	router := &corev1alpha1.ExpertRouter{}
	if err := r.Client.Get(ctx, req.NamespacedName, router); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	logger := log.FromContext(ctx)

	if err := r.validateRouter(ctx, router); err != nil {
		router.Status.Phase = "Invalid"
		router.Status.ActiveExperts = 0
		router.Status.Conditions = []corev1alpha1.Condition{{
			Type:    corev1alpha1.ConditionValidationFailed,
			Status:  "True",
			Reason:  "InvalidRouterConfig",
			Message: err.Error(),
		}}
		_ = r.Client.Status().Update(ctx, router)
		return ctrl.Result{}, nil
	}

	activeExperts := int32(len(router.Spec.Experts))
	if activeExperts > 0 {
		router.Status.Phase = "Ready"
		router.Status.ActiveExperts = activeExperts
		router.Status.Conditions = []corev1alpha1.Condition{{
			Type:   corev1alpha1.ConditionReady,
			Status: "True",
		}}
	} else {
		router.Status.Phase = "Empty"
		router.Status.ActiveExperts = 0
		router.Status.Conditions = []corev1alpha1.Condition{{
			Type:    corev1alpha1.ConditionReady,
			Status:  "False",
			Reason:  "NoExpertsConfigured",
			Message: "No experts configured in router",
		}}
	}

	_ = r.Client.Status().Update(ctx, router)
	logger.Info("router validated", "activeExperts", activeExperts)

	return ctrl.Result{}, nil
}

// SetupWithManager registers the reconciler with the controller manager.
func (r *ExpertRouterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&corev1alpha1.ExpertRouter{}).Complete(r)
}

// SelectExpert finds the best matching expert for a given capability set.
// Returns the expert ref or the default expert.
func (r *ExpertRouterReconciler) SelectExpert(ctx context.Context, router *corev1alpha1.ExpertRouter, capabilities []string) string {
	logger := log.FromContext(ctx)

	var bestMatch *corev1alpha1.ExpertMatch
	bestMatches := 0

	for i := range router.Spec.Experts {
		expert := &router.Spec.Experts[i]
		if len(expert.Capabilities) == 0 {
			// Expert with no specific capabilities matches everything
			return expert.ExpertRef
		}
		matches := 0
		for _, cap := range capabilities {
			for _, expertCap := range expert.Capabilities {
				if cap == expertCap {
					matches++
					break
				}
			}
		}
		if matches > bestMatches || (matches == bestMatches && expert.Priority > bestMatch.Priority) {
			bestMatch = &router.Spec.Experts[i]
			bestMatches = matches
		}
	}

	if bestMatch != nil {
		logger.Info("selected expert", "expert", bestMatch.ExpertRef, "capabilities", bestMatches)
		return bestMatch.ExpertRef
	}

	logger.Info("no expert matched, using default")
	return router.Spec.DefaultExpert
}

// validateRouter checks that the router configuration is valid.
func (r *ExpertRouterReconciler) validateRouter(ctx context.Context, router *corev1alpha1.ExpertRouter) error {
	if len(router.Spec.Experts) == 0 {
		return fmt.Errorf("at least one expert must be configured")
	}

	for _, expert := range router.Spec.Experts {
		if expert.ExpertRef != "" {
			if err := r.resolveExpertRef(ctx, router, expert.ExpertRef); err != nil {
				return fmt.Errorf("expert %q invalid: %w", expert.ExpertRef, err)
			}
		}
	}

	if router.Spec.DefaultExpert != "" {
		if err := r.resolveExpertRef(ctx, router, router.Spec.DefaultExpert); err != nil {
			return fmt.Errorf("default expert %q invalid: %w", router.Spec.DefaultExpert, err)
		}
	}

	return nil
}

// resolveExpertRef looks up a referenced expert (Agent or ModelEndpoint).
func (r *ExpertRouterReconciler) resolveExpertRef(ctx context.Context, router *corev1alpha1.ExpertRouter, ref string) error {
	agent := &corev1alpha1.Agent{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: ref, Namespace: router.Namespace}, agent); err == nil {
		return nil
	}

	ep := &corev1alpha1.ModelEndpoint{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: ref, Namespace: router.Namespace}, ep); err == nil {
		return nil
	}

	return fmt.Errorf("expert reference %q not found (checked Agent and ModelEndpoint)", ref)
}
