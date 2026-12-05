// File: operator/internal/controllers/modelshard_controller.go
// Purpose: Reconciles ModelShard resources and validates shard topology.
// Product/business importance: enables prefill/decode disaggregation orchestration.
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

// ModelShardReconciler reconciles ModelShard resources.
type ModelShardReconciler struct {
	Client client.Client
}

// Reconcile validates shard topology and updates availability status.
func (r *ModelShardReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	shard := &corev1alpha1.ModelShard{}
	if err := r.Client.Get(ctx, req.NamespacedName, shard); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	logger := log.FromContext(ctx)

	// Validate shard configuration
	if err := r.validateShard(ctx, shard); err != nil {
		r.updateStatus(ctx, shard, "Invalid", 0, []corev1alpha1.Condition{{
			Type:    corev1alpha1.ConditionValidationFailed,
			Status:  "True",
			Reason:  "InvalidShardConfig",
			Message: err.Error(),
		}})
		return ctrl.Result{}, nil
	}

	// Count active shards
	activeShards := int32(0)
	if shard.Spec.Prefill != nil {
		activeShards++
	}
	if shard.Spec.Decode != nil {
		activeShards++
	}
	if shard.Spec.Combined != nil {
		activeShards++
	}

	if activeShards > 0 {
		r.updateStatus(ctx, shard, "Ready", activeShards, []corev1alpha1.Condition{{
			Type:   corev1alpha1.ConditionReady,
			Status: "True",
		}})
		logger.Info("shard validated", "activeShards", activeShards, "routing", shard.Spec.RoutingPolicy)
	} else {
		r.updateStatus(ctx, shard, "Empty", 0, []corev1alpha1.Condition{{
			Type:    corev1alpha1.ConditionReady,
			Status:  "False",
			Reason:  "NoShardsConfigured",
			Message: "No prefill, decode, or combined shards configured",
		}})
	}

	return ctrl.Result{}, nil
}

// SetupWithManager registers the reconciler with the controller manager.
func (r *ModelShardReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&corev1alpha1.ModelShard{}).Complete(r)
}

// validateShard checks that the shard configuration is valid.
func (r *ModelShardReconciler) validateShard(ctx context.Context, shard *corev1alpha1.ModelShard) error {
	hasPrefill := shard.Spec.Prefill != nil
	hasDecode := shard.Spec.Decode != nil
	hasCombined := shard.Spec.Combined != nil

	if !hasPrefill && !hasDecode && !hasCombined {
		return fmt.Errorf("at least one of prefill, decode, or combined must be configured")
	}

	// Disaggregated mode requires both prefill and decode
	if hasPrefill && hasDecode && !hasCombined {
		if shard.Spec.RoutingPolicy == "" {
			shard.Spec.RoutingPolicy = "pipeline"
		}
	}

	// Validate that ModelEndpointRef exists if specified
	if shard.Spec.ModelEndpointRef != "" {
		_, err := r.resolveEndpoint(ctx, shard)
		if err != nil {
			return fmt.Errorf("model endpoint reference invalid: %w", err)
		}
	}

	return nil
}

// resolveEndpoint looks up the referenced ModelEndpoint.
func (r *ModelShardReconciler) resolveEndpoint(ctx context.Context, shard *corev1alpha1.ModelShard) (*corev1alpha1.ModelEndpoint, error) {
	ep := &corev1alpha1.ModelEndpoint{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: shard.Spec.ModelEndpointRef, Namespace: shard.Namespace}, ep); err != nil {
		return nil, fmt.Errorf("get model endpoint: %w", err)
	}
	return ep, nil
}

// GetRoutingEndpoints returns the routing endpoints for this shard.
// Returns (prefillURL, decodeURL, combinedURL, activeMode).
func (r *ModelShardReconciler) GetRoutingEndpoints(ctx context.Context, shard *corev1alpha1.ModelShard) (string, string, string, string) {
	var prefillURL, decodeURL, combinedURL string

	if shard.Spec.Prefill != nil && shard.Spec.ModelEndpointRef != "" {
		ep, err := r.resolveEndpoint(ctx, shard)
		if err == nil && ep.Spec.URL != "" {
			prefillURL = ep.Spec.URL
		}
	}
	if shard.Spec.Decode != nil && shard.Spec.ModelEndpointRef != "" {
		ep, err := r.resolveEndpoint(ctx, shard)
		if err == nil && ep.Spec.URL != "" {
			decodeURL = ep.Spec.URL
		}
	}
	if shard.Spec.Combined != nil && shard.Spec.ModelEndpointRef != "" {
		ep, err := r.resolveEndpoint(ctx, shard)
		if err == nil && ep.Spec.URL != "" {
			combinedURL = ep.Spec.URL
		}
	}

	// Determine active mode
	mode := "direct"
	if shard.Spec.RoutingPolicy == "pipeline" && prefillURL != "" && decodeURL != "" {
		mode = "disaggregated"
	} else if combinedURL != "" {
		mode = "combined"
	}

	return prefillURL, decodeURL, combinedURL, mode
}

func (r *ModelShardReconciler) updateStatus(ctx context.Context, shard *corev1alpha1.ModelShard, phase string, activeShards int32, conditions []corev1alpha1.Condition) {
	shard.Status.Phase = phase
	shard.Status.ActiveShards = activeShards
	shard.Status.Conditions = conditions
	_ = r.Client.Status().Update(ctx, shard)
}
