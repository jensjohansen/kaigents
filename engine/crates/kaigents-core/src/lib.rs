//! File: engine/crates/kaigents-core/src/lib.rs
//! Purpose: Core domain primitives for the Kaigents execution engine.
//! Product/business importance: defines stable run identifiers, DAG execution model, run timeline events, MCP tool plane integration, model serving, and artifacts used across the platform.
//!
//! Copyright (c) 2026 John K Johansen
//! License: MIT (see LICENSE)

pub mod artifacts;
pub mod context_manager;
pub mod dag;
pub mod file_backed;
pub mod logging;
pub mod metrics;
pub mod model_serving;
pub mod nebulagraph_store;
pub mod resources;
#[cfg(feature = "rethinkdb")]
pub mod rethinkdb_store;
pub mod run_id;
#[cfg(feature = "s3")]
pub mod s3_store;
pub mod temporal_adapter;
pub mod timeline;
pub mod tool_plane;
pub mod runner_health;

// Re-export key public types for convenience
pub use artifacts::{
    Artifact, ArtifactId, ArtifactKind, ArtifactMetadata, ArtifactPlane, ArtifactStorageRef,
    ArtifactStore, InMemoryArtifactStore,
};
pub use context_manager::{
    ContextBudgetStrategy, ContextItem, ContextManager, ContextTier, DecomposedContext,
    FittedContext, ModelCandidate, RoutingPolicy, SummaryProvider,
};
pub use dag::{CancellationToken, DAGExecutor, ExecutionResult, Node, NodeId, StepType, DAG};
pub use file_backed::{
    artifacts_root_dir, default_state_dir, parse_uuid, timeline_events_path, FileArtifactStore,
    FileTimelineStore, FileToolContractStore,
};
pub use logging::init_logging;
pub use metrics::{
    gather_metrics, init_metrics, MODEL_TOKENS_TOTAL, RUNS_TOTAL, RUN_DURATION_SECONDS,
    TOOL_INVOCATIONS_TOTAL,
};
pub use model_serving::{
    ChatChoice, ChatCompletionRequest, ChatCompletionResponse, ChatMessage, Embedding,
    EmbeddingsRequest, EmbeddingsResponse, HttpOpenAIModelClient, InMemoryModelClient,
    ModelCapabilities, ModelClient, ModelEndpoint, ModelPlane, Usage,
};
pub use run_id::RunId;
#[cfg(feature = "s3")]
pub use s3_store::{S3ArtifactStore, S3Config};
pub use temporal_adapter::{
    ConsolidationRequest, ConsolidationState, StartWorkRequestRequest, TemporalAdapterClient,
    WorkItemDef as TemporalWorkItemDef, WorkRequestState as TemporalWorkRequestState,
};
pub use timeline::{EventId, EventType, TimelineEvent, TimelineStore};
pub use tool_plane::{
    HttpMcpClient, InMemoryMCPClient, InMemoryToolContractSink, MCPClient, TimelineSink,
    ToolContract, ToolContractSink, ToolPlane,
};
pub use runner_health::{
    HealthResponse, ModelMetrics, ModelStatus, RunnerStateManager, model_metrics_to_prometheus,
};

#[cfg(feature = "rethinkdb")]
pub use rethinkdb_store::{RethinkDbArtifactStore, RethinkDbConfig, RethinkDbTimelineStore};

pub use nebulagraph_store::{NebulaConfig, NebulaGraphStore};
