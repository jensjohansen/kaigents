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
