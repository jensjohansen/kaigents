// File: engine/crates/kaigents-core/src/resources.rs
// Purpose: Rust types for Kaigents Kubernetes resources.
// Product/business importance: enables the execution engine and CLI to interact with the control plane.
//
// Copyright (c) 2026 John K Johansen
// License: MIT (see LICENSE)

use kube::CustomResource;
use schemars::JsonSchema;
use serde::{Deserialize, Serialize};

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "Agent",
    namespaced
)]
#[kube(status = "AgentStatus")]
pub struct AgentSpec {
    pub runtime: Option<String>,
    #[serde(rename = "systemPrompt")]
    pub system_prompt: Option<String>,
    pub tools: Option<Vec<AgentToolRef>>,
    #[serde(rename = "modelEndpointRef")]
    pub model_endpoint_ref: Option<String>,
    #[serde(rename = "modelConnectorRef")]
    pub model_connector_ref: Option<String>,
    #[serde(rename = "modelSelection")]
    pub model_selection: Option<AgentModelSelection>,
    #[serde(rename = "modelName")]
    pub model_name: Option<String>,
    #[serde(rename = "allowedTools")]
    pub allowed_tools: Option<Vec<String>>,
    #[serde(rename = "defaultSkillRef")]
    pub default_skill_ref: Option<String>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct AgentToolRef {
    pub name: String,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct AgentStatus {
    pub phase: Option<String>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "Task",
    namespaced
)]
#[kube(status = "TaskStatus")]
pub struct TaskSpec {
    #[serde(rename = "agentName")]
    pub agent_name: Option<String>,
    pub prompt: Option<String>,
    #[serde(rename = "requiresGate")]
    pub requires_gate: Option<bool>,
    #[serde(rename = "skillRef")]
    pub skill_ref: Option<String>,
    pub metadata: Option<std::collections::HashMap<String, String>>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct TaskStatus {
    pub phase: Option<String>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "Process",
    namespaced
)]
#[kube(status = "ProcessStatus")]
pub struct ProcessSpec {
    pub steps: Vec<ProcessStep>,
    #[serde(rename = "maxReworkAttempts")]
    pub max_rework_attempts: Option<i32>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ProcessStep {
    pub id: String,
    pub name: String,
    #[serde(rename = "taskRef")]
    pub task_ref: String,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ProcessStatus {
    pub phase: Option<String>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[serde(rename_all = "camelCase")]
pub struct ExecutionContract {
    pub run_id: String,
    pub run_name: String,
    pub target_kind: String,
    pub target_name: String,
    pub input: String,
    pub model_endpoint_url: Option<String>,
    pub model_name: Option<String>,
    pub model_endpoint_name: Option<String>,
    pub system_prompt: Option<String>,
    pub mcp_server_url: Option<String>,
    pub mcp_server_name: Option<String>,
    pub search_tool_name: Option<String>,
    pub read_tool_name: Option<String>,
    pub context_window_size: Option<u32>,
    #[serde(rename = "skillName")]
    pub skill_name: Option<String>,
    #[serde(rename = "skillBody")]
    pub skill_body: Option<String>,
    #[serde(rename = "skillModelClass")]
    pub skill_model_class: Option<String>,
    #[serde(rename = "skillQualityGates")]
    pub skill_quality_gates: Option<Vec<SkillQualityGate>>,
    #[serde(rename = "skillRequiredTools")]
    pub skill_required_tools: Option<Vec<String>>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "ModelEndpoint",
    namespaced
)]
pub struct ModelEndpointSpec {
    pub url: Option<String>,
    #[serde(rename = "serviceDns")]
    pub service_dns: Option<String>,
    pub model: Option<String>,
    pub provider: Option<String>,
    #[serde(rename = "contextWindowSize")]
    pub context_window_size: Option<i32>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "Tool",
    namespaced
)]
pub struct ToolSpec {
    #[serde(rename = "mcpServerRef")]
    pub mcp_server_ref: Option<String>,
    #[serde(rename = "toolName")]
    pub tool_name: Option<String>,
    pub description: Option<String>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "MCPServer",
    namespaced
)]
pub struct MCPServerSpec {
    pub url: Option<String>,
    #[serde(rename = "kmcpName")]
    pub kmcp_name: Option<String>,
    pub transport: Option<String>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct SkillQualityGate {
    pub name: String,
    pub check: String,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "Skill",
    namespaced
)]
#[kube(status = "SkillStatus")]
pub struct SkillSpec {
    pub name: Option<String>,
    pub description: Option<String>,
    pub body: Option<String>,
    pub triggers: Option<Vec<String>>,
    #[serde(rename = "modelClass")]
    pub model_class: Option<String>,
    #[serde(rename = "requiredTools")]
    pub required_tools: Option<Vec<String>>,
    #[serde(rename = "contextBudget")]
    pub context_budget: Option<i32>,
    #[serde(rename = "qualityGates")]
    pub quality_gates: Option<Vec<SkillQualityGate>>,
    pub references: Option<std::collections::HashMap<String, String>>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct SkillStatus {
    pub phase: Option<String>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct AgentModelSelection {
    #[serde(rename = "modelSizeClass")]
    pub model_size_class: Option<String>,
    #[serde(rename = "requiredCapabilities")]
    pub required_capabilities: Option<Vec<String>>,
    #[serde(rename = "preferLocal")]
    pub prefer_local: Option<bool>,
    #[serde(rename = "preferredProvider")]
    pub preferred_provider: Option<String>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "ModelConnector",
    namespaced
)]
#[kube(status = "ModelConnectorStatus")]
pub struct ModelConnectorSpec {
    pub name: Option<String>,
    pub description: Option<String>,
    #[serde(rename = "criteria")]
    pub criteria: AgentModelSelection,
    #[serde(rename = "modelPoolRef")]
    pub model_pool_ref: Option<String>,
    #[serde(rename = "endpointRefs")]
    pub endpoint_refs: Option<Vec<String>>,
    pub priority: Option<i32>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ModelConnectorStatus {
    pub phase: Option<String>,
    #[serde(rename = "availableEndpoints")]
    pub available_endpoints: Option<i32>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "ModelPool",
    namespaced
)]
#[kube(status = "ModelPoolStatus")]
pub struct ModelPoolSpec {
    pub members: Vec<ModelPoolMember>,
    #[serde(rename = "selectionPolicy")]
    pub selection_policy: ModelPoolSelectionPolicy,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ModelPoolMember {
    pub name: String,
    #[serde(rename = "endpointRef")]
    pub endpoint_ref: String,
    pub priority: i32,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ModelPoolSelectionPolicy {
    pub strategy: String,
    pub fallback: String,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ModelPoolStatus {
    pub phase: Option<String>,
    #[serde(rename = "availableCount")]
    pub available_count: Option<i32>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct AgentRouting {
    #[serde(rename = "computeResource")]
    pub compute_resource: Option<String>,
    #[serde(rename = "nodeSelector")]
    pub node_selector: Option<std::collections::HashMap<String, String>>,
    #[serde(rename = "contextBudgetStrategy")]
    pub context_budget_strategy: Option<String>,
    #[serde(rename = "preferredContextWindow")]
    pub preferred_context_window: Option<i32>,
    #[serde(rename = "shardMode")]
    pub shard_mode: Option<String>,
    #[serde(rename = "shardRef")]
    pub shard_ref: Option<String>,
    #[serde(rename = "deploymentStrategy")]
    pub deployment_strategy: Option<String>,
    #[serde(rename = "persistentVolumeClaims")]
    pub persistent_volume_claims: Option<Vec<PersistentVolumeClaim>>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct PersistentVolumeClaim {
    pub name: String,
    #[serde(rename = "accessMode")]
    pub access_mode: Option<String>,
    #[serde(rename = "storageRequest")]
    pub storage_request: Option<String>,
    pub mount_path: Option<String>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ShardMember {
    pub name: String,
    #[serde(rename = "nodeSelector")]
    pub node_selector: Option<std::collections::HashMap<String, String>>,
    pub replicas: Option<i32>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "ModelShard",
    namespaced
)]
#[kube(status = "ModelShardStatus")]
pub struct ModelShardSpec {
    #[serde(rename = "modelEndpointRef")]
    pub model_endpoint_ref: Option<String>,
    pub prefill: Option<ShardMember>,
    pub decode: Option<ShardMember>,
    pub combined: Option<ShardMember>,
    #[serde(rename = "routingPolicy")]
    pub routing_policy: Option<String>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ModelShardStatus {
    pub phase: Option<String>,
    #[serde(rename = "activeShards")]
    pub active_shards: Option<i32>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ExpertMatch {
    #[serde(rename = "expertRef")]
    pub expert_ref: String,
    pub capabilities: Option<Vec<String>>,
    pub priority: Option<i32>,
    #[serde(rename = "maxRequests")]
    pub max_requests: Option<i32>,
}

#[derive(CustomResource, Serialize, Deserialize, Clone, Debug, JsonSchema)]
#[kube(
    group = "core.kaigents.io",
    version = "v1alpha1",
    kind = "ExpertRouter",
    namespaced
)]
#[kube(status = "ExpertRouterStatus")]
pub struct ExpertRouterSpec {
    pub experts: Vec<ExpertMatch>,
    #[serde(rename = "defaultExpert")]
    pub default_expert: Option<String>,
    #[serde(rename = "fallbackPolicy")]
    pub fallback_policy: Option<String>,
}

#[derive(Serialize, Deserialize, Clone, Debug, JsonSchema)]
pub struct ExpertRouterStatus {
    pub phase: Option<String>,
    #[serde(rename = "activeExperts")]
    pub active_experts: Option<i32>,
}
