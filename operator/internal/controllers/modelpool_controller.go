// File: operator/internal/controllers/modelpool_controller.go
// Purpose: Reconciles ModelPool resources and updates availability status.
// Product/business importance: makes model pool discovery and status observable.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package controllers

import (
	"context"

	corev1alpha1 "github.com/jensjohansen/kaigents/operator/api/core/v1alpha1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// ModelPoolReconciler reconciles ModelPool resources.
type ModelPoolReconciler struct {
	Client client.Client
}

// Reconcile validates members and counts available endpoints.
func (r *ModelPoolReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	ready := ReconcileReadyFunc[*corev1alpha1.ModelPool]{
		Client:   r.Client,
		NewEmpty: func() *corev1alpha1.ModelPool { return &corev1alpha1.ModelPool{} },
		GetSetStatus: func(obj *corev1alpha1.ModelPool) (ReadyStatusSetter, bool) {
			return &modelPoolStatusSetter{obj: obj}, true
		},
	}
	if err := ready.Reconcile(ctx, types.NamespacedName{Name: req.Name, Namespace: req.Namespace}); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

// SetupWithManager registers the reconciler with the controller manager.
func (r *ModelPoolReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&corev1alpha1.ModelPool{}).Complete(r)
}

type modelPoolStatusSetter struct {
	obj *corev1alpha1.ModelPool
}

func (s *modelPoolStatusSetter) GetObservedGeneration() int64 {
	return s.obj.Status.ObservedGeneration
}
func (s *modelPoolStatusSetter) SetObservedGeneration(value int64) {
	s.obj.Status.ObservedGeneration = value
}
func (s *modelPoolStatusSetter) SetPhase(value string) { s.obj.Status.Phase = value }
func (s *modelPoolStatusSetter) SetConditions(value []corev1alpha1.Condition) {
	s.obj.Status.Conditions = value
}
