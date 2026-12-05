// File: operator/internal/controllers/modelconnector_controller.go
// Purpose: Reconciles ModelConnector resources and resolves available endpoints.
// Product/business importance: enables Agent-to-model indirection for safe model upgrades.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package controllers

import (
	"context"
	"fmt"
	"strings"

	corev1alpha1 "github.com/jensjohansen/kaigents/operator/api/core/v1alpha1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// ModelConnectorReconciler reconciles ModelConnector resources.
type ModelConnectorReconciler struct {
	Client client.Client
}

// Reconcile resolves ModelEndpoint references into connector status.
func (r *ModelConnectorReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	ready := ReconcileReadyFunc[*corev1alpha1.ModelConnector]{
		Client:   r.Client,
		NewEmpty: func() *corev1alpha1.ModelConnector { return &corev1alpha1.ModelConnector{} },
		GetSetStatus: func(obj *corev1alpha1.ModelConnector) (ReadyStatusSetter, bool) {
			return &modelConnectorStatusSetter{obj: obj}, true
		},
	}
	if err := ready.Reconcile(ctx, types.NamespacedName{Name: req.Name, Namespace: req.Namespace}); err != nil {
		return ctrl.Result{}, err
	}

	// Resolve endpoints and update status
	connector := &corev1alpha1.ModelConnector{}
	if err := r.Client.Get(ctx, req.NamespacedName, connector); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	endpoints, err := r.ResolveEndpoints(ctx, connector)
	if err != nil {
		setter := &modelConnectorStatusSetter{obj: connector}
		setter.SetPhase("Error")
		setter.SetConditions([]corev1alpha1.Condition{{
			Type:    corev1alpha1.ConditionReconcileError,
			Status:  "True",
			Reason:  "ResolveEndpointsFailed",
			Message: err.Error(),
		}})
		return ctrl.Result{}, nil
	}

	if len(endpoints) > 0 {
		setter := &modelConnectorStatusSetter{obj: connector}
		setter.SetPhase("Ready")
		setter.SetConditions([]corev1alpha1.Condition{{
			Type:   corev1alpha1.ConditionReady,
			Status: "True",
		}})
	} else {
		setter := &modelConnectorStatusSetter{obj: connector}
		setter.SetPhase("NoEndpoints")
		setter.SetConditions([]corev1alpha1.Condition{{
			Type:    corev1alpha1.ConditionReady,
			Status:  "False",
			Reason:  "NoMatchingEndpoints",
			Message: "No ModelEndpoints match the connector criteria",
		}})
	}

	return ctrl.Result{}, nil
}

// SetupWithManager registers the reconciler with the controller manager.
func (r *ModelConnectorReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&corev1alpha1.ModelConnector{}).Complete(r)
}

type modelConnectorStatusSetter struct {
	obj *corev1alpha1.ModelConnector
}

func (s *modelConnectorStatusSetter) GetObservedGeneration() int64 {
	return s.obj.Status.ObservedGeneration
}
func (s *modelConnectorStatusSetter) SetObservedGeneration(value int64) {
	s.obj.Status.ObservedGeneration = value
}
func (s *modelConnectorStatusSetter) SetPhase(value string) { s.obj.Status.Phase = value }
func (s *modelConnectorStatusSetter) SetConditions(value []corev1alpha1.Condition) {
	s.obj.Status.Conditions = value
}

// ResolveEndpoints returns the list of ModelEndpoint names resolved for this connector.
func (r *ModelConnectorReconciler) ResolveEndpoints(ctx context.Context, connector *corev1alpha1.ModelConnector) ([]string, error) {
	logger := log.FromContext(ctx)

	var endpoints []string

	// If ModelPoolRef is set, resolve through the pool
	if connector.Spec.ModelPoolRef != "" {
		pool := &corev1alpha1.ModelPool{}
		err := r.Client.Get(ctx, types.NamespacedName{Name: connector.Spec.ModelPoolRef, Namespace: connector.Namespace}, pool)
		if err != nil {
			logger.Info("ModelPoolRef not found", "pool", connector.Spec.ModelPoolRef, "connector", connector.Name)
			return nil, nil
		}
		for _, member := range pool.Spec.Members {
			endpoints = append(endpoints, member.EndpointRef)
		}
		return endpoints, nil
	}

	// Otherwise use explicit EndpointRefs
	endpoints = connector.Spec.EndpointRefs
	if len(endpoints) == 0 {
		// Auto-resolve: find all ModelEndpoints matching the connector's criteria
		endpoints, err := r.autoResolve(ctx, connector)
		if err != nil {
			return nil, fmt.Errorf("auto-resolve failed: %w", err)
		}
		return endpoints, nil
	}

	return endpoints, nil
}

// autoResolve finds ModelEndpoints matching the connector's selection criteria.
func (r *ModelConnectorReconciler) autoResolve(ctx context.Context, connector *corev1alpha1.ModelConnector) ([]string, error) {
	var endpointList corev1alpha1.ModelEndpointList
	if err := r.Client.List(ctx, &endpointList, client.InNamespace(connector.Namespace)); err != nil {
		return nil, fmt.Errorf("list ModelEndpoints: %w", err)
	}

	var matches []string
	criteria := connector.Spec.Criteria

	for _, ep := range endpointList.Items {
		if matchesCriteria(ep, criteria) {
			matches = append(matches, ep.Name)
		}
	}

	return matches, nil
}

// matchesCriteria checks if a ModelEndpoint matches the connector's selection criteria.
func matchesCriteria(ep corev1alpha1.ModelEndpoint, criteria corev1alpha1.ConnectorSelectionCriteria) bool {
	// Model size class filter
	if criteria.ModelSizeClass != "" {
		if !strings.Contains(strings.ToLower(ep.Spec.Model), strings.ToLower(criteria.ModelSizeClass)) {
			return false
		}
	}

	// Capability filter
	for _, cap := range criteria.Capabilities {
		switch cap {
		case corev1alpha1.CapabilityReasoning:
			if !ep.Spec.Capabilities.Chat {
				return false
			}
		case corev1alpha1.CapabilityVision:
			// Vision support indicated by chat capability for now
			if !ep.Spec.Capabilities.Chat {
				return false
			}
		case corev1alpha1.CapabilityToolUse, corev1alpha1.CapabilityCoding:
			// Tool-use and coding are model features not reflected in endpoint spec
			// We rely on tags/labels for these; accept endpoint as matching
		case corev1alpha1.CapabilityGeneral:
			// General capability is a baseline; always matches
		}
	}

	// Local-only filter
	if criteria.IsLocal != nil && *criteria.IsLocal {
		if ep.Labels["kaigents.io/on-prem"] != "true" && ep.Labels["kaigents.io/local"] != "true" {
			return false
		}
	}

	// Provider filter
	if criteria.PreferredProvider != "" {
		if !strings.EqualFold(ep.Spec.Provider, criteria.PreferredProvider) {
			return false
		}
	}

	return true
}
