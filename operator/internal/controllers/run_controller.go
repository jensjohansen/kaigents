// File: operator/internal/controllers/run_controller.go
// Purpose: Reconciles Run resources and updates readiness status.
// Product/business importance: marks runs as Ready while execution is not yet implemented.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	corev1alpha1 "github.com/jensjohansen/kaigents/operator/api/core/v1alpha1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func appendIfValue(envs []corev1.EnvVar, name string, value string) []corev1.EnvVar {
	if value == "" {
		return envs
	}
	return append(envs, corev1.EnvVar{Name: name, Value: value})
}

func deriveMCPServerURL(server *corev1alpha1.MCPServer, namespace string) string {
	if server == nil {
		return ""
	}
	if server.Spec.URL != "" {
		return server.Spec.URL
	}
	if server.Spec.Transport == "http" && server.Spec.KMCPName != "" {
		return fmt.Sprintf("http://%s.%s.svc.cluster.local", server.Spec.KMCPName, namespace)
	}
	return ""
}

func (r *RunReconciler) resolveSkill(ctx context.Context, skillRef, namespace string) (*corev1alpha1.Skill, bool) {
	if skillRef == "" {
		return nil, false
	}
	skill := &corev1alpha1.Skill{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: skillRef, Namespace: namespace}, skill); err != nil {
		return nil, false
	}
	return skill, true
}

// RunReconciler reconciles Run resources.
type RunReconciler struct {
	Client client.Client
}

// Reconcile drives Run execution by creating a Kubernetes Job and reflecting its status.
func (r *RunReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	run := &corev1alpha1.Run{}
	if err := r.Client.Get(ctx, req.NamespacedName, run); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	jobName := req.Name + "-exec"
	jobKey := types.NamespacedName{Name: jobName, Namespace: req.Namespace}
	job := &batchv1.Job{}
	jobExists := true
	if err := r.Client.Get(ctx, jobKey, job); err != nil {
		if apierrors.IsNotFound(err) {
			jobExists = false
		} else {
			_ = r.updateRunStatus(ctx, run, "Failed", "Failed to read execution Job: "+err.Error(), corev1alpha1.ConditionReconcileError, "True")
			return ctrl.Result{}, err
		}
	}

	if !jobExists {
		if run.Status.Phase == "Queued" {
			activeRuns := &corev1alpha1.RunList{}
			if err := r.Client.List(ctx, activeRuns, client.InNamespace(req.Namespace)); err == nil {
				activeCount := 0
				for _, ar := range activeRuns.Items {
					if ar.Name == run.Name {
						continue
					}
					if ar.Status.Phase == "Running" || ar.Status.Phase == "Pending" {
						activeCount++
					}
				}
				if activeCount > 0 {
					return ctrl.Result{RequeueAfter: 3 * time.Second}, nil
				}
			}
		} else {
			maxConcurrent := 1
			if v := os.Getenv("KAIGENTS_MAX_CONCURRENT_RUNS"); v != "" {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					maxConcurrent = n
				}
			}
			activeRuns := &corev1alpha1.RunList{}
			if err := r.Client.List(ctx, activeRuns, client.InNamespace(req.Namespace)); err == nil {
				activeCount := 0
				for _, ar := range activeRuns.Items {
					if ar.Name == run.Name {
						continue
					}
					if ar.Status.Phase == "Running" || ar.Status.Phase == "Pending" {
						activeCount++
					}
				}
				if activeCount >= maxConcurrent {
					_ = r.updateRunStatus(ctx, run, "Queued", "Waiting for concurrent runs to complete", corev1alpha1.ConditionReady, "False")
					return ctrl.Result{RequeueAfter: 3 * time.Second}, nil
				}
			}
		}

		runnerImage := os.Getenv("KAIGENTS_RUNNER_IMAGE")
		if runnerImage == "" {
			runnerImage = "busybox:1.36"
		}

		resolvedModelEndpointURL := ""
		resolvedModelName := ""
		resolvedModelEndpointName := ""
		resolvedSystemPrompt := ""
		resolvedMCPServerURL := ""
		resolvedMCPServerName := ""
		resolvedSearchToolName := ""
		resolvedReadToolName := ""
		resolvedNodeSelector := make(map[string]string)
		resolvedContextWindowSize := int32(0)
		preferredWindow := int32(0)
		resolvedSkillName := ""
		resolvedSkillBody := ""
		resolvedSkillModelClass := ""
		var resolvedSkillQualityGates []corev1alpha1.SkillQualityGate
		var resolvedSkillRequiredTools []string
		var resolvedCredentialSecretRefs []string

		if run.Spec.Routing != nil {
			preferredWindow = run.Spec.Routing.PreferredContextWindow
			for k, v := range run.Spec.Routing.NodeSelector {
				resolvedNodeSelector[k] = v
			}
		}

		modelEndpointRef := ""
		runModelName := run.Spec.ModelName
		if run.Spec.ModelEndpointRef != "" {
			modelEndpointRef = run.Spec.ModelEndpointRef
		}

		if run.Spec.Target.Kind == "Agent" {
			agent := &corev1alpha1.Agent{}
			if err := r.Client.Get(ctx, types.NamespacedName{Name: run.Spec.Target.Name, Namespace: req.Namespace}, agent); err != nil {
				_ = r.updateRunStatus(ctx, run, "Failed", fmt.Sprintf("agent %q could not be resolved: %v", run.Spec.Target.Name, err), corev1alpha1.ConditionReconcileError, "True")
				return ctrl.Result{}, nil
			} else {
			modelEndpointRef = firstNonEmpty(modelEndpointRef, agent.Spec.ModelEndpointRef)

			// Resolve ModelConnector if Agent references one (takes precedence over direct endpoint)
			if agent.Spec.ModelConnectorRef != "" {
				connector := &corev1alpha1.ModelConnector{}
				if err := r.Client.Get(ctx, types.NamespacedName{Name: agent.Spec.ModelConnectorRef, Namespace: req.Namespace}, connector); err != nil {
					_ = r.updateRunStatus(ctx, run, "Failed",
						fmt.Sprintf("model connector %q could not be resolved: %v", agent.Spec.ModelConnectorRef, err),
						corev1alpha1.ConditionReconcileError, "True")
					return ctrl.Result{}, nil
				} else {
					// If connector has endpoint refs, use the first one
					if len(connector.Spec.EndpointRefs) > 0 {
						modelEndpointRef = firstNonEmpty(modelEndpointRef, connector.Spec.EndpointRefs[0])
					} else if connector.Spec.ModelPoolRef != "" {
						// Connector points to a pool — use the pool's top-priority member
						pool := &corev1alpha1.ModelPool{}
						if err := r.Client.Get(ctx, types.NamespacedName{Name: connector.Spec.ModelPoolRef, Namespace: req.Namespace}, pool); err == nil {
							var best corev1alpha1.ModelPoolMember
							bestIdx := -1
							for i, m := range pool.Spec.Members {
								if bestIdx == -1 || m.Priority < best.Priority {
									best = m
									bestIdx = i
								}
							}
							if bestIdx >= 0 && best.EndpointRef != "" {
								modelEndpointRef = firstNonEmpty(modelEndpointRef, best.EndpointRef)
							}
						}
					}
				}
			}

			resolvedModelName = firstNonEmpty(runModelName, agent.Spec.ModelName)
			resolvedSystemPrompt = agent.Spec.SystemPrompt

				if agent.Spec.Routing != nil {
					if preferredWindow == 0 {
						preferredWindow = agent.Spec.Routing.PreferredContextWindow
					}
					for k, v := range agent.Spec.Routing.NodeSelector {
						if _, exists := resolvedNodeSelector[k]; !exists {
							resolvedNodeSelector[k] = v
						}
					}
				}

				allowedSet := make(map[string]struct{}, len(agent.Spec.AllowedTools))
				for _, t := range agent.Spec.AllowedTools {
					allowedSet[t] = struct{}{}
				}
				hasAllowlist := len(allowedSet) > 0

				for _, toolRef := range agent.Spec.Tools {
					tool := &corev1alpha1.Tool{}
					if err := r.Client.Get(ctx, types.NamespacedName{Name: toolRef.Name, Namespace: req.Namespace}, tool); err != nil {
						continue
					}

					if hasAllowlist {
						if _, permitted := allowedSet[tool.Spec.ToolName]; !permitted {
							_ = r.updateRunStatus(ctx, run, "Failed",
								fmt.Sprintf("tool %q (toolName=%q) is not in the agent allowedTools list; execution blocked", toolRef.Name, tool.Spec.ToolName),
								corev1alpha1.ConditionReconcileError, "True")
							return ctrl.Result{}, nil
						}
					}

					if resolvedSearchToolName == "" && tool.Spec.ToolName == "searxng_web_search" {
						resolvedSearchToolName = tool.Spec.ToolName
					}
					if resolvedReadToolName == "" && tool.Spec.ToolName == "web_url_read" {
						resolvedReadToolName = tool.Spec.ToolName
					}

					if resolvedMCPServerName == "" {
						resolvedMCPServerName = firstNonEmpty(tool.Spec.MCPServerRef, resolvedMCPServerName)
					}

					if tool.Spec.MCPServerRef != "" && resolvedMCPServerURL == "" {
						mcpServer := &corev1alpha1.MCPServer{}
						if err := r.Client.Get(ctx, types.NamespacedName{Name: tool.Spec.MCPServerRef, Namespace: req.Namespace}, mcpServer); err == nil {
							resolvedMCPServerName = firstNonEmpty(resolvedMCPServerName, mcpServer.Name, mcpServer.Spec.KMCPName)
							resolvedMCPServerURL = firstNonEmpty(deriveMCPServerURL(mcpServer, req.Namespace), resolvedMCPServerURL)
						}
					}
				}
			}

			if skill, ok := r.resolveSkill(ctx, agent.Spec.DefaultSkillRef, req.Namespace); ok {
				resolvedSkillName = skill.Spec.Name
				resolvedSkillBody = skill.Spec.Body
				resolvedSkillModelClass = skill.Spec.ModelClass
				if skill.Spec.QualityGates != nil {
					resolvedSkillQualityGates = append([]corev1alpha1.SkillQualityGate(nil), skill.Spec.QualityGates...)
				}
				if skill.Spec.RequiredTools != nil {
					resolvedSkillRequiredTools = append([]string(nil), skill.Spec.RequiredTools...)
				}
				if skill.Spec.CredentialSecretRefs != nil {
					resolvedCredentialSecretRefs = append([]string(nil), skill.Spec.CredentialSecretRefs...)
				}
			} else if agent.Spec.DefaultSkillRef != "" {
				_ = r.updateRunStatus(ctx, run, "Failed", fmt.Sprintf("agent skill %q could not be resolved", agent.Spec.DefaultSkillRef), corev1alpha1.ConditionReconcileError, "True")
				return ctrl.Result{}, nil
			}
		} else if run.Spec.Target.Kind == "Process" {
			process := &corev1alpha1.Process{}
			if err := r.Client.Get(ctx, types.NamespacedName{Name: run.Spec.Target.Name, Namespace: req.Namespace}, process); err == nil && len(process.Spec.Steps) > 0 {
				firstStep := process.Spec.Steps[0]
				task := &corev1alpha1.Task{}
				if err := r.Client.Get(ctx, types.NamespacedName{Name: firstStep.TaskRef, Namespace: req.Namespace}, task); err == nil && task.Spec.AgentName != "" {
					agent := &corev1alpha1.Agent{}
					if err := r.Client.Get(ctx, types.NamespacedName{Name: task.Spec.AgentName, Namespace: req.Namespace}, agent); err == nil {
					modelEndpointRef = firstNonEmpty(modelEndpointRef, agent.Spec.ModelEndpointRef)

					// Resolve ModelConnector if Agent references one (takes precedence over direct endpoint)
					if agent.Spec.ModelConnectorRef != "" {
						connector := &corev1alpha1.ModelConnector{}
						if err := r.Client.Get(ctx, types.NamespacedName{Name: agent.Spec.ModelConnectorRef, Namespace: req.Namespace}, connector); err != nil {
							_ = r.updateRunStatus(ctx, run, "Failed",
								fmt.Sprintf("model connector %q could not be resolved: %v", agent.Spec.ModelConnectorRef, err),
								corev1alpha1.ConditionReconcileError, "True")
							return ctrl.Result{}, nil
						} else {
							if len(connector.Spec.EndpointRefs) > 0 {
								modelEndpointRef = firstNonEmpty(modelEndpointRef, connector.Spec.EndpointRefs[0])
							} else if connector.Spec.ModelPoolRef != "" {
								pool := &corev1alpha1.ModelPool{}
								if err := r.Client.Get(ctx, types.NamespacedName{Name: connector.Spec.ModelPoolRef, Namespace: req.Namespace}, pool); err == nil {
									var best corev1alpha1.ModelPoolMember
									bestIdx := -1
									for i, m := range pool.Spec.Members {
										if bestIdx == -1 || m.Priority < best.Priority {
											best = m
											bestIdx = i
										}
									}
									if bestIdx >= 0 && best.EndpointRef != "" {
										modelEndpointRef = firstNonEmpty(modelEndpointRef, best.EndpointRef)
									}
								}
							}
						}
					}

					resolvedModelName = firstNonEmpty(runModelName, agent.Spec.ModelName)
					resolvedSystemPrompt = agent.Spec.SystemPrompt

						if agent.Spec.Routing != nil {
							if preferredWindow == 0 {
								preferredWindow = agent.Spec.Routing.PreferredContextWindow
							}
							for k, v := range agent.Spec.Routing.NodeSelector {
								if _, exists := resolvedNodeSelector[k]; !exists {
									resolvedNodeSelector[k] = v
								}
							}
						}

						for _, toolRef := range agent.Spec.Tools {
							tool := &corev1alpha1.Tool{}
							if err := r.Client.Get(ctx, types.NamespacedName{Name: toolRef.Name, Namespace: req.Namespace}, tool); err != nil {
								continue
							}
							if resolvedSearchToolName == "" && tool.Spec.ToolName == "searxng_web_search" {
								resolvedSearchToolName = tool.Spec.ToolName
							}
							if resolvedReadToolName == "" && tool.Spec.ToolName == "web_url_read" {
								resolvedReadToolName = tool.Spec.ToolName
							}
							if resolvedMCPServerName == "" {
								resolvedMCPServerName = firstNonEmpty(tool.Spec.MCPServerRef, resolvedMCPServerName)
							}
							if tool.Spec.MCPServerRef != "" && resolvedMCPServerURL == "" {
								mcpServer := &corev1alpha1.MCPServer{}
								if err := r.Client.Get(ctx, types.NamespacedName{Name: tool.Spec.MCPServerRef, Namespace: req.Namespace}, mcpServer); err == nil {
									resolvedMCPServerName = firstNonEmpty(resolvedMCPServerName, mcpServer.Name, mcpServer.Spec.KMCPName)
									resolvedMCPServerURL = firstNonEmpty(deriveMCPServerURL(mcpServer, req.Namespace), resolvedMCPServerURL)
								}
							}
						}

						skillRef := firstNonEmpty(task.Spec.SkillRef, agent.Spec.DefaultSkillRef)
						if skill, ok := r.resolveSkill(ctx, skillRef, req.Namespace); ok {
							resolvedSkillName = skill.Spec.Name
							resolvedSkillBody = skill.Spec.Body
							resolvedSkillModelClass = skill.Spec.ModelClass
							if skill.Spec.QualityGates != nil {
								resolvedSkillQualityGates = append([]corev1alpha1.SkillQualityGate(nil), skill.Spec.QualityGates...)
							}
							if skill.Spec.RequiredTools != nil {
								resolvedSkillRequiredTools = append([]string(nil), skill.Spec.RequiredTools...)
							}
							if skill.Spec.CredentialSecretRefs != nil {
								resolvedCredentialSecretRefs = append([]string(nil), skill.Spec.CredentialSecretRefs...)
							}
						} else if skillRef != "" {
							_ = r.updateRunStatus(ctx, run, "Failed", fmt.Sprintf("task skill %q could not be resolved", skillRef), corev1alpha1.ConditionReconcileError, "True")
							return ctrl.Result{}, nil
						}
					}
				}
			} else {
				resolvedModelName = runModelName
			}
		} else {
			resolvedModelName = runModelName
		}

		if modelEndpointRef != "" {
			me := &corev1alpha1.ModelEndpoint{}
			if err := r.Client.Get(ctx, types.NamespacedName{Name: modelEndpointRef, Namespace: req.Namespace}, me); err == nil {
				resolvedModelEndpointURL = firstNonEmpty(me.Spec.URL, me.Spec.ServiceDNS)
				resolvedModelName = firstNonEmpty(resolvedModelName, me.Spec.Model)
				resolvedModelEndpointName = firstNonEmpty(me.Name, resolvedModelEndpointName)
				resolvedContextWindowSize = me.Spec.ContextWindowSize
			}
		}

		if resolvedContextWindowSize == 0 && preferredWindow != 0 {
			resolvedContextWindowSize = preferredWindow
		}

		contract := ExecutionContract{
			RunID:             string(run.UID),
			RunName:           run.Name,
			TargetKind:        run.Spec.Target.Kind,
			TargetName:        run.Spec.Target.Name,
			Input:             run.Spec.Input,
			ModelEndpointURL:  resolvedModelEndpointURL,
			ModelName:         resolvedModelName,
			ModelEndpointName: resolvedModelEndpointName,
			SystemPrompt:      resolvedSystemPrompt,
			MCPServerURL:      resolvedMCPServerURL,
			MCPServerName:     resolvedMCPServerName,
			SearchToolName:    resolvedSearchToolName,
			ReadToolName:      resolvedReadToolName,
			ContextWindowSize: uint32(resolvedContextWindowSize),
			SkillName:         resolvedSkillName,
			SkillBody:         resolvedSkillBody,
			SkillModelClass:   resolvedSkillModelClass,
			SkillQualityGates: resolvedSkillQualityGates,
			SkillRequiredTools: resolvedSkillRequiredTools,
		}

		contractJSON, err := json.Marshal(contract)
		if err != nil {
			_ = r.updateRunStatus(ctx, run, "Failed", "Failed to marshal execution contract: "+err.Error(), corev1alpha1.ConditionReconcileError, "True")
			return ctrl.Result{}, err
		}

		jobEnv := []corev1.EnvVar{
			{Name: "KAIGENTS_EXECUTION_CONTRACT", Value: string(contractJSON)},
		}

		passThroughEnvNames := []string{
			"KAIGENTS_MODEL_API_KEY",
			"KAIGENTS_STORE",
			"KAIGENTS_STATE_DIR",
			"KAIGENTS_RETHINKDB_HOST",
			"KAIGENTS_RETHINKDB_PORT",
			"KAIGENTS_RETHINKDB_DB",
			"KAIGENTS_RETHINKDB_USER",
			"KAIGENTS_RETHINKDB_PASSWORD",
			"KAIGENTS_MODEL_TIMEOUT_SECS",
			"KAIGENTS_MCP_TIMEOUT_MS",
			"KAIGENTS_TEMPORAL_ADAPTER_URL",
			"KAIGENTS_QDRANT_URL",
			"KAIGENTS_S3_ENDPOINT",
			"KAIGENTS_S3_REGION",
			"KAIGENTS_S3_BUCKET",
			"KAIGENTS_S3_ACCESS_KEY",
			"KAIGENTS_S3_SECRET_KEY",
			"KAIGENTS_S3_FORCE_PATH_STYLE",
			"KAIGENTS_MODEL_MAX_TOKENS",
		}
		for _, name := range passThroughEnvNames {
			if value := os.Getenv(name); value != "" {
				jobEnv = append(jobEnv, corev1.EnvVar{Name: name, Value: value})
			}
		}

		var jobEnvFrom []corev1.EnvFromSource
		for _, secretName := range resolvedCredentialSecretRefs {
			if secretName == "" {
				continue
			}
			jobEnvFrom = append(jobEnvFrom, corev1.EnvFromSource{
				SecretRef: &corev1.SecretEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: secretName},
				},
			})
		}

		job = &batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      jobName,
				Namespace: req.Namespace,
				Labels: map[string]string{
					"core.kaigents.io/run": req.Name,
				},
			},
			Spec: batchv1.JobSpec{
				BackoffLimit: int32ptr(0),
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{
							"core.kaigents.io/run": req.Name,
						},
					},
					Spec: corev1.PodSpec{
						ServiceAccountName: firstNonEmpty(os.Getenv("KAIGENTS_RUNNER_SERVICEACCOUNT"), "default"),
						RestartPolicy:      corev1.RestartPolicyNever,
						NodeSelector:       resolvedNodeSelector,
						Containers: []corev1.Container{
							{
								Name:    "runner",
								Image:   runnerImage,
								Command: []string{"kaigents", "runner"},
								Env:     jobEnv,
								EnvFrom: jobEnvFrom,
							},
						},
					},
				},
			},
		}
		job.SetOwnerReferences([]metav1.OwnerReference{ownerRefForRun(run)})

		if err := r.Client.Create(ctx, job); err != nil {
			_ = r.updateRunStatus(ctx, run, "Failed", "Failed to create execution Job: "+err.Error(), corev1alpha1.ConditionReconcileError, "True")
			return ctrl.Result{}, err
		}

		_ = r.updateRunStatus(ctx, run, "Pending", "Execution Job created", corev1alpha1.ConditionReady, "False")
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}

	phase, message := phaseFromJob(job)
	conditionType, conditionStatus := conditionForPhase(phase)

	if phase == "Succeeded" {
		outputsCM := &corev1.ConfigMap{}
		cmKey := types.NamespacedName{Name: req.Name + "-outputs", Namespace: req.Namespace}
		if err := r.Client.Get(ctx, cmKey, outputsCM); err == nil {
			run.Status.Outputs = outputsCM.Data
		}
	}

	if err := r.updateRunStatus(ctx, run, phase, message, conditionType, conditionStatus); err != nil {
		return ctrl.Result{}, err
	}

	if phase == "Succeeded" || phase == "Failed" {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{RequeueAfter: 2 * time.Second}, nil
}

// SetupWithManager registers the reconciler with the controller manager.
func (r *RunReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1alpha1.Run{}).
		Owns(&batchv1.Job{}).
		Complete(r)
}

func (r *RunReconciler) updateRunStatus(
	ctx context.Context,
	run *corev1alpha1.Run,
	phase string,
	message string,
	conditionType corev1alpha1.ConditionType,
	conditionStatus string,
) error {
	run.Status.ObservedGeneration = run.GetGeneration()
	run.Status.Phase = phase
	run.Status.Message = message

	now := time.Now().Format(time.RFC3339)
	run.Status.Conditions = []corev1alpha1.Condition{
		{
			Type:               conditionType,
			Status:             conditionStatus,
			LastTransitionTime: now,
			Reason:             "Reconciled",
			Message:            message,
		},
	}

	return r.Client.Status().Update(ctx, run)
}

func ownerRefForRun(run *corev1alpha1.Run) metav1.OwnerReference {
	return metav1.OwnerReference{
		APIVersion: corev1alpha1.GroupVersion.String(),
		Kind:       "Run",
		Name:       run.Name,
		UID:        run.UID,
		Controller: boolptr(true),
	}
}

func phaseFromJob(job *batchv1.Job) (string, string) {
	if job.Status.Failed > 0 {
		return "Failed", "Execution Job failed"
	}
	if job.Status.Succeeded > 0 {
		return "Succeeded", "Execution Job succeeded"
	}
	if job.Status.Active > 0 {
		return "Running", "Execution Job running"
	}
	return "Pending", "Execution Job pending"
}

func conditionForPhase(phase string) (corev1alpha1.ConditionType, string) {
	if phase == "Succeeded" {
		return corev1alpha1.ConditionReady, "True"
	}
	if phase == "Failed" {
		return corev1alpha1.ConditionReconcileError, "True"
	}
	return corev1alpha1.ConditionReady, "False"
}

func int32ptr(value int32) *int32 { return &value }

func boolptr(value bool) *bool { return &value }
