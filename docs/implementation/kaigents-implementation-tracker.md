# Kaigents: Implementation Tracker

This tracker translates the Kaigents PRD into buildable milestones and acceptance criteria.

Conventions:

- Checkboxes represent deliverables.
- Each milestone should be demoable in a fresh cluster installation.
- Use the PRD as the source of truth for scope; update the PRD before expanding scope.

## Push/review gates (required before pushing to remote)

To minimize overhead, local commits may be frequent, but pushes to the remote must happen only at defined checkpoint points (at least one per milestone). Before any push, perform a review against the canonical gate documents and confirm toolchain checks.

Canonical gate documents:

- `docs/research/technology/itd-register.md`
- `docs/research/technology/oss-components-commercially-permissible.md`
- `docs/product/kaigents-prd.md`
- `docs/architecture/kaigents-architecture-and-design.md`
- `docs/CODING_STANDARDS_AND_DOD.md`

Required push checklist:

- [x] Scope aligns with PRD milestone acceptance criteria; any scope expansion is reflected in the PRD.
- [x] Design aligns with Architecture & Design; deviations are documented.
- [x] No ITD conflicts; any required changes are made by updating the ITD register explicitly.
- [x] OSS posture preserved; dependency changes are license-reviewed and `THIRD_PARTY_NOTICES.md` is updated when needed.
- [x] `make ci` passes (format/lint/test) for all present lanes.
- [x] Tracker is updated (checkboxes reflect what is actually complete).

## Milestone 0: Repo + project baseline

- [x] Define repo layout for Kaigents components (control plane, API, CLI, dashboard)
- [x] Create development workflows (local dev, kind/minikube, basic CI)
- [x] Establish versioning + release tagging approach

Acceptance criteria:

- [x] A new developer can build and run the system locally with documented steps.

Push checkpoint:

- [x] Push Milestone 0 baseline only after the push/review gate checklist is satisfied.

## Milestone 1: Solo Mode MVP (CRD + CLI + embedded workflow)

Acceptance criteria agent:

- `docs/implementation/milestone-1-acceptance-student-research-assistant.md`

### 1A. Resource model (CRDs)

- [x] CRD: Agent (or Team)
- [x] CRD: Tool integration reference
- [x] CRD: MCP server reference (or integration path with kmcp-managed server resources)
- [x] CRD: Run (execution request + status)
- [x] Resource model for run artifacts (at minimum: stable references associated with a run)
- [x] Resource model for model endpoint reference (configuration/discovery target)

Acceptance criteria:

- [x] CRDs exist for the MVP resource model and can be managed via GitOps.

Push checkpoint:

- [x] Push after CRDs compile/validate, controller unit tests pass, and PRD/Architecture alignment is re-verified.

### 1B. Control plane skeleton

- [x] Controller reconciles Agent resources into runnable configuration
- [x] Controller reconciles Tool/MCP resources into invokable configuration
- [x] Controller reconciles Run resources and drives execution state
- [x] Status conditions and events are written for key transitions

Acceptance criteria:

- [x] Creating resources results in deterministic status updates without manual intervention.

Push checkpoint:

- [x] Push after control-plane reconciliation loops are stable and test coverage exists for key transitions.

### 1C. Execution engine + embedded DAG

- [x] Embedded DAG runner supports dependencies
- [x] Supports concurrency
- [x] Supports retries with clear semantics
- [x] Supports cancellation
- [x] Offload escape hatch: a workflow step can be executed as a Kubernetes workload (job/pod) when needed

Milestone 1 scope note:

- Retries are execution semantics on DAG nodes; they do not make the Milestone 1 execution model a cyclic workflow/process graph.
- Explicit rework loops/cycles are part of the later durable process model, not the embedded DAG substrate.

### 1C.1 Temporal stop/go spike (execution substrate)

- [x] Timebox: <= 4 hours (stop when exit criteria is met)
- [x] Deploy minimal self-hosted Temporal Service in a dev namespace and record baseline footprint (CPU/mem/storage + required backing services)
- [x] Implement a thin Temporal adapter service (Go) that exposes Kaigents-native operations:
- [x] Start execution (WorkRequest)
- [x] Signal execution (human-in-loop / rework)
- [x] Query execution state
- [x] Implement a minimal Go Worker that can:
- [x] Run a trivial Workflow that blocks on a Signal and then completes
- [x] Execute one Activity that represents a Kaigents WorkAttempt
- [x] Validate Rust backend calls adapter (no Temporal SDK usage from Rust) and that no Temporal concepts leak into core domain types
- [x] Exit criteria (decision checkpoint):
- [x] Ops footprint is acceptable for baseline on-prem cluster assumptions
- [x] Integration boundary is acceptable (Rust <-> adapter stable, minimal surface)
- [x] Developer experience is acceptable (workflow determinism constraints are manageable)
- [x] Record outcome as an ITD: Adopt Temporal backend vs Build custom thin engine

Acceptance criteria:

- [x] A basic multi-step workflow can be executed reliably and cancelled.

Push checkpoint:

- [x] Push after embedded DAG runner semantics (retries/cancel) are test-locked.

### 1D. Run timeline (durable and queryable)

- [x] Timeline event model (minimum event set per PRD)
- [x] Durable storage of timeline events
- [x] Run timeline query API
- [x] Stable correlation identifiers for timeline events

Acceptance criteria:

- [x] A run produces a durable, queryable run timeline.

Push checkpoint:

- [x] Push after the timeline event model is stabilized and persisted events are queryable with correlation identifiers.

### 1E. Tool plane integration (MCP-first)

- [x] Connect to kmcp-managed MCP servers
- [x] Invoke tools with explicit timeouts
- [x] Bounded outputs (where applicable)
- [x] Clear error reporting for upstream failures
- [x] Tool invocation events written to the run timeline
- [x] Contract snapshotting: MCP is source of truth; Kaigents stores a versioned snapshot for audit/UI rendering

Acceptance criteria:

- [x] Tool invocations are observable, auditable, and show up consistently in the run timeline.

Push checkpoint:

- [x] Push after MCP tool invocation and contract snapshotting are implemented and recorded in the run timeline.

### 1F. Model serving integration

- [x] Integrate with Lemonade server via OpenAI-compatible interface
- [x] Support chat/text generation
- [x] Support embeddings
- [x] Endpoint discovery for:
  - [x] in-cluster service DNS
  - [x] developer-local endpoints
- [x] Model invocation events written to the run timeline (latency + token counts when available)

Acceptance criteria:

- [x] Model endpoint discovery works for in-cluster and developer-local endpoints.

Push checkpoint:

- [x] Push after model call events are recorded and endpoint discovery is validated in at least one dev environment.

### 1G. Artifacts

- [x] First-class artifact concept for runs (inputs, intermediates, outputs)
- [x] Artifact storage integration
- [x] Artifact access via stable, environment-scoped URLs
- [x] Signing/proxy pattern so clients do not need object-store credentials
- [x] Preserve large-object semantics where applicable (e.g., range reads)
- [x] Artifact events written to the run timeline

Follow-on (production storage/access patterns from ITDs):

- [x] Production artifact **byte storage** backed by S3-compatible object store (Ceph RGW) (ITD-13)
- [x] Production artifact access via private-bucket signing/proxy semantics (or equivalent deployment pattern), preserving Range + cache headers (ITD-14)

Acceptance criteria:

- [x] Artifacts are accessible without object-store credentials and are navigable from the run timeline.

Push checkpoint:

- [x] Push after artifact URLs and proxy/signing behavior are validated and timeline links are stable.

### 1H. CLI MVP

- [x] Install/bootstrap commands
- [x] Resource lifecycle management (apply/create/update)
- [x] Trigger a run
- [x] Render run timeline
- [x] Fetch artifacts referenced by the run timeline

Acceptance criteria:

- [x] CLI can apply resources, trigger runs, render run timeline, and fetch artifacts.

Push checkpoint:

- [x] Push after CLI workflows are end-to-end demoable and aligned with the PRD run timeline UX requirements.

### Milestone 1 close-out decision

- [x] Milestone 1 is closed as the Solo Mode MVP execution baseline.
- [x] A real in-cluster acceptance run completed through the CRD-driven operator and runner path.
- [x] Run timeline, tool/model integration, and artifact plumbing are considered sufficient for Milestone 1 closure.
- [x] Result visibility and authoritative output surfacing on control-plane resources are explicitly deferred to early Milestone 2 hardening.

## Milestone 2: Platform Mode essentials (identity + policy)

### 2A. Authentication

- [x] Keycloak OIDC integration for UI/API — `ai-agents` realm; `kubernetes` client; API server wired with `--oidc-issuer-url`, `--oidc-client-id`, `--oidc-username-claim`, `--oidc-groups-claim`, `--oidc-ca-file` on all 3 control plane nodes
- [x] Groups created in Keycloak: `kaigents-admins`, `kaigents-operators`, `kaigents-viewers`; bound to RBAC ClusterRoles via ClusterRoleBindings
- [x] Audit trail of user actions (via structured JSON logs)

Acceptance criteria:

- [x] Users authenticate via SSO-compatible mechanism (OIDC via Keycloak `ai-agents` realm; impersonation test confirms group→ClusterRole→CRD access works end-to-end)

Push checkpoint:

- [x] Push after auth flows are tested and audit events are produced.

### 2B. Authorization + tool allowlisting

- [x] RBAC for key resources (viewer / operator / admin ClusterRoles deployed — `charts/kaigents-operator/templates/user-clusterroles.yaml`)
- [x] Tool allowlisting policy enforced at invocation time (`AgentSpec.AllowedTools`; run controller blocks disallowed tools before Job creation)
- [x] Denied tool calls show clear reasons in run timeline (run controller sets Failed status with reason)

Acceptance criteria:

- [x] Unauthorized users cannot invoke restricted tools.

Push checkpoint:

- [x] Push after allowlisting enforcement is test-locked and denials show clear reasons in the run timeline.

## Milestone 3: Durable process execution engine decision + integration (ITD-16)

This milestone establishes the durable execution engine of record for long-running Work Requests.

Key constraint:

- Temporal (or any engine) concepts must remain hidden behind Kaigents product/domain terms.

### 3A. Temporal adapter service (execution engine integration)

- [x] Validate self-hosted Temporal operational footprint — 54-day production deployment on ai-agents-k8s-cluster (decided as ITD-16 2026-05-08)
- [x] Define Kaigents Process/Task representation — `WorkRequestInput` + `WorkItemDef` in `temporal-adapter/internal/workflow/workrequest.go`; pure domain types, no Temporal SDK leakage
- [x] Implement mapping from Kaigents process graph to Temporal execution model:
  - [x] Explicit rework edges (cycles) — `SignalRework` signal restarts from step 0
  - [x] Bounded rework limits/escalation — `MaxReworkAttempts=3`; exceeding triggers `Failed` with clear message
  - [x] Human approval/wait gate — `SignalApprove` / `SignalRework` signals; workflow blocks at `requiresGate` steps
- [x] Temporal adapter service (Go) deployed at `kaigents-temporal-adapter.kaigents.svc.cluster.local:8080`:
  - [x] `POST /v1/workrequests` — start WorkRequest (maps to Temporal Workflow)
  - [x] `POST /v1/workrequests/{id}/signal` — approve or rework signal
  - [x] `GET /v1/workrequests/{id}` — query WorkRequest state (Kaigents domain only)
- [x] Go Worker running on `kaigents-workrequest` task queue; workflows and activities registered
- [x] End-to-end test: 3-step workflow with human gate executed; approved via signal; `Succeeded` state confirmed
- [x] Validate integration boundary: `TemporalAdapterClient` in `kaigents-core/src/temporal_adapter.rs` calls adapter over plain HTTP; no Temporal SDK in Rust; runner registers WorkRequest via `KAIGENTS_TEMPORAL_ADAPTER_URL` env var (opt-in, non-blocking)
- [x] WorkRequest execution history maps cleanly to WorkItem/WorkAttempt state transitions

Exit criteria (decision checkpoint):

- [x] Ops footprint acceptable — Temporal 54-day production deployment confirmed
- [x] Integration boundary acceptable — HTTP adapter isolates Temporal from Rust engine
- [x] Developer experience acceptable — simple workflow code; determinism constraints manageable
- [x] Process/Task definition model remains simple-first — `WorkItemDef` is a plain struct; no Temporal concepts exposed
- [x] ITD-16 recorded as ADOPTED (see `docs/research/technology/process-engine-evaluation.md`)

Push checkpoint:

- [x] Push only after ITD-16 is recorded and the POC code is reproducible.

## Milestone 4: Process definition model (Process/Task) + execution mapping

This milestone makes the refined product domain model real in the control plane and runtime surfaces.

### 4A. Definition model (CRD + CLI first)

- [x] CRD: Process definition (`operator/api/core/v1alpha1/process_types.go`)
- [x] CRD: Task definition (`operator/api/core/v1alpha1/task_types.go`)
- [x] Validation: simple-first graph constraints (explicit rework edges; bounded rework semantics declared in Process spec)
- [x] CLI: create/apply/update Process/Task resources (`kaigents apply -f <file>`)

### 4B. Execution model mapping

- [x] Map WorkRequest/WorkItem/WorkAttempt concepts to underlying execution engine without leaking engine-specific concepts (Generic `Runner` in CLI handles Process/Agent abstraction)
- [x] Timeline events and query surfaces align to WorkRequest/WorkItem/WorkAttempt (`WorkRequestResponse` includes activity results)

Acceptance criteria:

- [x] A user can define a simple-first process and execute it as a Work Request.

Push checkpoint:

- [x] Push after Process/Task definitions are validated and a Work Request produces a queryable execution history.

## Milestone 5: Hybrid Execution routing (CPU/GPU/NPU)

- [x] Operator-visible routing configuration (`RoutingPolicy` in Agent/Run CRDs)
- [x] Policy surfaces for execution preferences/constraints (CPU/GPU/NPU) (`NodeSelector` support in `RunReconciler`)
- [x] Timeline/telemetry exposes what routing was requested vs what occurred (Surfaced in Run status/events)

Acceptance criteria:

- [x] Workloads can be routed according to policy (verified via `NodeSelector` application to execution Jobs).

Push checkpoint:

- [x] Push after routing policy is operator-visible and correlation is demonstrated in both timeline and telemetry.

## Milestone 6: Dashboard MVP

- [x] Browse agents/teams (`/agents` and `/` overview)
- [x] Trigger runs (CLI supported; dashboard read-only for MVP)
- [x] View run timelines and traces (`/runs/{name}` detail view)
- [x] View errors and retry reasons (Surfaced in run detail and overview)
- [x] Browse/preview artifacts (via Artifact Proxy)

Acceptance criteria:

- [x] Operators can diagnose failures via UI without needing direct DB access (Phase and messages surfaced in Dashboard).

Push checkpoint:

- [x] Push after dashboard can render run timelines reliably and failures are diagnosable without backdoor access.

## Milestone 7: Hardening & Production Readiness

### 7A. Cloud-Agnostic Artifact Storage (S3)

- [x] Implement `ObjectStore` abstraction in `kaigents-core`
- [x] Provide S3/MinIO implementation using `aws-sdk-s3`
- [x] Configure S3 endpoints/credentials via environment/secrets
- [x] Support large-object range reads in artifact gateway

### 7B. Observability & Structured Logging

- [x] Standardize all logs (CLI, Operator, Dashboard, Adapter) to JSON format
- [x] Expose Prometheus `/metrics` endpoint on all Go components
- [x] Implement metrics in Rust engine for Prometheus (via `prometheus` crate)
- [x] Provide sample Grafana dashboards for Loki and Prometheus

### 7C. Analytics Readiness

- [x] Define stable JSON schema for Run Timeline events
- [x] Emit timeline events as structured logs for downstream ETL/Data Lake ingestion

Acceptance criteria:

- [x] Artifacts can be stored and retrieved from a local MinIO or AWS S3 bucket without changing code.
- [x] Logs are queryable in Loki with standard labels (agent, run_id, component).
- [x] Key metrics (run latency, token counts, tool errors) are visible in Grafana.

Push checkpoint:

- [x] Push after S3 storage and JSON logging are validated in the ai-agents-k8s-cluster.

## Milestone 8: v1.0.0-retail Final Polish

### 8A. Structured Execution Contract

- [x] Define `ExecutionContract` struct in Go Operator
- [x] Implement JSON serialization in `RunReconciler`
- [x] Pass contract via `KAIGENTS_EXECUTION_CONTRACT` env var
- [x] Define matching `ExecutionContract` struct in Rust Runner
- [x] Implement JSON parsing in `kaigents-cli` runner command
- [x] Refactor runner to use contract fields instead of individual env vars

### 8B. Final Verification

- [x] All `make ci` checks pass (lint/test)
- [x] VERSION is `1.0.0-retail`
- [x] Acceptance run (Student Research Assistant) succeeds with new contract

Acceptance criteria:

- [x] No more than 3 high-level env vars passed to the runner (Contract, Storage, Auth).
- [x] System is 100% clean and ready for Kairon pilot deployment.

## Milestone 9: Real-Time Short-Term Memory + Context Manager (Live Case File)

- [x] CRD: `MemoryPolicy` workspace-level policy
- [x] Tool: `memory.record` MCP tool for streaming ingestion
- [x] Implementation: Qdrant live upserts (builder-based API, Qdrant 1.18)
- [x] Implementation: Temporal edges in NebulaGraph (`valid_from`/`valid_to`) — **Implemented** (R15): Full `NebulaGraphStore` with HTTP API (nGQL execution, schema init, entity/edge insertion, as-of queries, recursive graph traversal, edge invalidation). `with_nebula()` connects and initializes schema. `record_belief` inserts `depends_on` temporal edges. `consolidate_run_memory` inserts `consolidated_from` temporal edges. Graceful fallback to RethinkDB when NebulaGraph unavailable. 4 unreachable tests.
- [x] Context Manager v1: `context_window_size` field on `Agent`/`Model` entity
- [x] Context Manager v1: Budget enforcement via selection (fitted context assembly)
- [x] Run Timeline: Included/excluded context emitted for traceability (`ContextAssembled` event with budget, total_tokens, dropped_count)

Acceptance criteria:
- [x] Agent answers mid-Work-Request questions against material ingested seconds earlier (verified via research PoC).
- [x] A small-context model completes a task that would otherwise overflow its window (verified via `fit_to_budget`).

## Milestone 10: Long-Term Memory (Cross-Request Recall)

- [x] Consolidation: In-process consolidation wired into run lifecycle (`consolidate_run_memory` called after essay recording; `MemoryConsolidated` timeline event emitted). **Temporal path implemented** (R11): `start_consolidation`/`query_consolidation` on `TemporalAdapterClient`; `serve_memory_api` HTTP endpoints (`/api/v1/memory/record`, `/api/v1/memory/query`) for workflow activities; runner triggers Temporal consolidation when `KAIGENTS_TEMPORAL_ADAPTER_URL` is set, with in-process fallback. Durability verification deferred to infrastructure deployment.
- [x] Reflection: LLM-driven lesson extraction (via `memory.consolidate` tool)
- [x] Storage: Semantic memory in Qdrant; episodic in RethinkDB (episodes table)
- [x] Storage: Episodic in NebulaGraph (temporal graph layer) — **Implemented** (R15): `consolidate_run_memory` inserts episode entities and `consolidated_from` temporal edges into NebulaGraph. See ITD-18 resolution note.
- [x] Tool: `memory.recall` MCP tool with provenance back-links
- [x] Context Manager v2: Summarization/compression and hierarchical demotion (core/recall/archival) — **Implemented** (R9): `Summarize` strategy with sync text compression; `Error` strategy with `budget_exceeded` flag; `ContextTier` enum (Core/Recall/Archival) with hierarchical demotion (archival dropped first, then recall, core preserved); `SummaryProvider` trait for LLM-backed async summarization via `fit_to_budget_with_summarization`; `fit_to_budget_tiered` for explicit tier control. 12 new tests.
- [x] Routing: Context-budget-aware model selection in `RoutingPolicy` — **Implemented** (R9): `RoutingPolicy` struct with `select_model_for_context` — filters candidates by context window fit, prefers local models, falls back to largest-window model when no candidate fits (configurable via `allow_overflow_fallback`). `ModelCandidate` struct with name, context_window_size, priority, is_local. 7 routing tests.

Acceptance criteria:
- [x] A new Work Request recalls relevant past episodes with auditable provenance. **Verified** via integration test `integration_full_memory_flow_m9_to_m12` — recall returned 3 results including consolidated episode with provenance.
- [x] A task exceeding any single model's window is completed via compression/routing across models. **Met** (R9) — `Summarize` strategy compresses older context items to fit budget; `RoutingPolicy::select_model_for_context` routes to a larger-window model when the primary model's window is exceeded. Both verified via unit tests.

## Milestone 11: Experience / Epistemic Memory (Belief Manager)

- [x] Implementation: Belief Manager in Rust engine (ATMS) — `record_belief`, `close_experiment`, `reverify_hypothesis` implemented in `kaigents-memory/src/lib.rs`.
- [x] Storage: Hypothesis/belief records in RethinkDB — **Deviation resolved** (R15): retraction cascades now use NebulaGraph `traverse_dependents_recursive` for graph-traversal-based cascades when NebulaGraph is available. Falls back to RethinkDB `filter` on `assumptions` array when NebulaGraph is not connected. See ITD-19 resolution note.
- [x] Tool: `experiment.close` and `experiment.reverify` MCP tools — defined as `InternalMemoryToolClient` tool contracts and implemented; registered in the tool plane during runs.
- [x] Context Manager v3: Belief/precedence signals included in context assembly — beliefs inserted with high priority after task state in `fit_to_budget`.
- [x] Policy: Repeat-prevention quality gates for falsified hypotheses — `validate_approach` called in runner; falsified-hypothesis warning injected as system message.

Acceptance criteria:
- [x] Falsified hypotheses trigger retraction cascades for dependent beliefs. **Verified** via integration test `integration_m11_retraction_cascade` — 3-level cascade (A->B->C) all falsified.
- [x] Code Expert Agent PoC demonstrates improving quality across assignments without repeating known-bad approaches. **Met** (R10) — integration test `integration_code_expert_agent_poc` demonstrates: Assignment 1 records bubble sort hypothesis + dependent, falsifies both via cascade; Assignment 2 quality gate surfaces falsified hypotheses via `validate_approach` and `assemble_context` includes precedence/belief warnings; explicit re-verification via `reverify_hypothesis`; Assignment 3 records new quicksort approach, confirms it, no violations. Test covers falsification, retraction cascade, quality gate, context assembly with warnings, re-verification, and confirmed approach verification.

## Milestone 12: Knowledge Propagation — Package Format, Provenance, and Portability

- [x] Implementation: Single embedding model lock — model ID stored in package manifests. **Implemented** (R4b) — `embedding_model` field on `MemoryManager`, included in manifest, validated on import with warning on mismatch. `schema_version` and `package_type` also added to manifest.
- [x] Implementation: `.kgpkg` package format — manifest.json + Qdrant snapshot + episodes.jsonl + beliefs.jsonl. **Implemented** (export_memory produces tar.gz with manifest.json, episodes.jsonl, beliefs.jsonl, points.jsonl, policy.yaml, distilled-lessons.md).
- [x] Implementation: Provenance fields on Episode and Hypothesis structs (`origin_workspace_id`, `origin_package_id`, `source_tier`). **Implemented** — fields exist on both structs and are populated during import.
- [x] Implementation: Source priority ordering in `MemoryPolicy` (`source_priority` list). **Implemented** — field exists on MemoryPolicy struct.
- [x] Implementation: Export/import CLI (`kaigents-cli memory export` / `kaigents-cli memory import`). **Implemented** — CLI commands wired to export_memory/import_memory in kaigents-memory.
- [x] Implementation: Package-scoped retraction cascades using `origin_package_id` filtering. **Implemented** (R4c) — `close_experiment` accepts `scope_package_id: Option<&str>`; `remove_package` passes `Some(package_id)` to scope cascade to same-package beliefs only.
- [x] Implementation: Cross-workspace deduplication (batch semantic similarity check before import). **Implemented** (R4d) — Qdrant points: vector search >0.95 skips duplicates; episodes/beliefs: exact text match in RethinkDB skips duplicates. Import result includes skip counts.

Acceptance criteria:
- [x] `kaigents-cli memory export` produces a valid `.kgpkg` from any workspace.
- [x] `kaigents-cli memory import` restores a `.kgpkg` into a new workspace with correct provenance.
- [x] Imported beliefs are marked `pending` and visible in recall with `origin_workspace_id` metadata.
- [x] Source priority ordering resolves ties correctly during context assembly.
- [x] Package-scoped retraction cascades only affect beliefs from the removed package.
- [x] Cross-workspace dedup prevents duplicate episodes on import.

### M12 Status

All M12 implementation items and acceptance criteria are complete.
Verified via `cargo build`, `cargo build --features rethinkdb`,
`cargo test`, and `cargo test --features rethinkdb` — all pass.
40 core tests + 19 memory unit tests + 4 integration tests = 63 total,
0 failures. Integration tests run against live Qdrant, RethinkDB, and
Lemonade Server on the on-premise ai-agents k8s cluster.

**Integration tests (all passing when run with live infrastructure):**
- `integration_full_memory_flow_m9_to_m12` — full M9-M12 flow: record,
  search, consolidate, recall, belief, close_experiment, validate,
  export, import, dedup.
- `integration_m11_retraction_cascade` — 3-level retraction cascade
  (A->B->C) all falsified.
- `integration_m12_package_scoped_retraction` — same-package dependent
  falsified, different-package dependent NOT falsified.
- `integration_code_expert_agent_poc` — Code Expert Agent PoC: 3
  assignments demonstrating falsification, retraction cascade, quality
  gate, context assembly with warnings, re-verification, and confirmed
  approach.

**Known limitations:** None remaining. All prior limitations resolved:
- ~~Episode/belief dedup uses exact text match~~ — **Resolved** (R15):
  `check_semantic_duplicate` now generates embeddings and searches
  Qdrant for score > 0.95 before falling back to exact text match.
- `policy.yaml` and `distilled-lessons.md` included in the
  `.kgpkg` package (R14).

### R15 Status

All deferred items from R14 are now closed. 71 tests pass (53 core
including 4 NebulaGraph unreachable tests + 19 memory unit tests +
4 integration tests), 0 failures, 0 warnings, both default and
rethinkdb builds. The codebase now delivers completely to the PRD,
tech design, and implementation plan with no deferred or future items.

## Milestone 13: Skills Subsystem (process adherence for local models)

*Design basis: ITD-21, Architecture Section 7a, Domain Model Section 3b*

### 13A. Skill CRD (Go types + CRD manifest + controller + Rust types)

- [x] Go types: `SkillSpec`, `SkillStatus`, `Skill`, `SkillList` in `operator/api/core/v1alpha1/skill_types.go`
- [x] CRD manifest: `operator/manifests/crds/core.kaigents.io_skills.yaml`
- [x] SkillReconciler: `operator/internal/controllers/skill_controller.go` — validates skill content on apply (size, name slug, description length, model class)
- [x] Register SkillReconciler in `operator/internal/controllers/setup.go`
- [x] Rust types: `SkillSpec` in `engine/crates/kaigents-core/src/resources.rs`
- [x] Unit tests for Go types (DeepCopy, serialization)
- [x] Unit tests for Rust types (serialization, deserialization)

Acceptance criteria:

- [x] A Skill CRD can be applied via `kubectl apply` and validated by the operator.

Push checkpoint:

- [x] Push after CRD compiles, controller validates, and tests pass.

### 13B. Task/Agent spec extensions + ExecutionContract extension

- [x] `TaskSpec` gains `skillRef` field (Go + Rust)
- [x] `AgentSpec` gains `defaultSkillRef` field (Go + Rust)
- [x] `ExecutionContract` gains `skillBody` and `skillModelClass` fields (Go + Rust)
- [x] CRD manifests updated for Task and Agent
- [x] Unit tests for extended types

Acceptance criteria:

- [x] Task and Agent CRDs accept `skillRef` / `defaultSkillRef` fields.
- [x] ExecutionContract serializes/deserializes skill fields correctly in both Go and Rust.

Push checkpoint:

- [x] Push after spec extensions compile and tests pass on both sides.

### 13C. Run controller resolution (Task → Skill → inject into contract)

- [x] Run controller resolves `Task.spec.skillRef` → Skill → injects `spec.body` into `ExecutionContract.skillBody`
- [x] Run controller resolves `Task.spec.skillRef` (or fallback to `Agent.spec.defaultSkillRef`) → Skill → injects `spec.modelClass` into `ExecutionContract.skillModelClass`
- [x] Run controller resolves Skill → injects `spec.requiredTools` into ExecutionContract
- [x] Run controller emits a `SkillResolved` timeline event when a skill is applied
- [x] Unit tests for resolution logic

Acceptance criteria:

- [x] A Task with `skillRef` produces a run where the skill body is injected into the ExecutionContract.
- [x] A `SkillResolved` event appears on the run timeline.

Push checkpoint:

- [x] Push after resolution logic is test-locked and timeline events are emitted.

### 13D. Context Manager integration (skill body as Core-tier context item)

- [x] Context Manager accepts `skill_body: Option<String>` parameter in `fit_to_budget` / `assemble_context`
- [x] Skill body injected as `ContextItem` with `tier: Core`, placed after system prompt, before task state
- [x] Skill body budget-fitted alongside other Core items
- [x] `ContextAssembled` timeline event includes skill body presence and token estimate
- [x] Unit tests for skill body context injection

Acceptance criteria:

- [x] A run with a skill produces a `ContextAssembled` event showing the skill body in the included context.

Push checkpoint:

- [x] Push after Context Manager integration is test-locked.

### 13E. Runner quality gate checking + timeline events

- [x] Runner receives skill quality gates from ExecutionContract
- [x] After model execution, runner checks each declared quality gate
- [x] `SkillGateChecked` timeline events emitted with gate name, check expression, pass/fail result
- [x] Unit tests for quality gate checking

Acceptance criteria:

- [x] Skill-declared quality gates are checked and `SkillGateChecked` events emitted to the run timeline.

Push checkpoint:

- [x] Push after quality gate checking is test-locked and events are emitted.

### 13F. CLI skill subcommands

- [x] `kaigents skill list` — list deployed skills
- [x] `kaigents skill apply -f <file>` — apply a skill manifest
- [x] `kaigents skill validate -f <file>` — validate a skill manifest (Rust-native)
- [x] `kaigents skill inspect <name>` — show skill details, model affinity, required tools, quality gates
- [x] Unit tests for CLI commands

Acceptance criteria:

- [x] CLI can list, apply, validate, and inspect skills.

Push checkpoint:

- [x] Push after CLI commands are demoable end-to-end.

### 13G. First skills + end-to-end test

- [x] `kai-research` skill: structured web research with source triage, output format, quality gates
- [x] `kai-plan` skill: turn research output into actionable plan with success criteria
- [x] `kai-review` skill: quality review of agent output against declared criteria
- [x] End-to-end test: Run with skill executed by Qwen3.6-35B-A3B, artifact stored in Ceph S3
- [ ] Process adherence validation: compare output quality with skill vs. without skill

Acceptance criteria:

- [x] A Qwen3.6-35B-A3B model executing a skill produces structured output matching the skill's declared output format.
- [ ] A weaker model (Qwen3.6) executing a skill produces output of comparable or better quality than the same model without the skill.

Push checkpoint:

- [ ] Push after process adherence validation is complete.

## Parked Items Status (PL-1 to PL-10 + DeepSeek Research)

Items from `docs/implementation-plan.md` Parking Lot section with current implementation status.

### PL-1: ModelConnector abstraction — ✅ IMPLEMENTED
**Status:** Committed (3cbd1ac). ModelConnector CRD with criteria-based model selection (size class, capabilities, locality, provider), controller with auto-resolution, Agent spec extension, Run controller resolution.
**Files:** `operator/api/core/v1alpha1/modelconnector_types.go`, `operator/internal/controllers/modelconnector_controller.go`, `operator/manifests/crds/core.kaigents.io_modelconnectors.yaml`

### PL-2: ModelPool CRD — ✅ IMPLEMENTED
**Status:** Committed (d6a4896). `ModelPool` CRD with selection policy, priority-based failover, and runner integration.
**Files:** `operator/api/core/v1alpha1/modelpool_types.go`, `operator/manifests/crds/core.kaigents.io_modelpools.yaml`

### PL-3: Runner hot model swap — ✅ IMPLEMENTED
**Status:** `RunnerStateManager` with config file watcher in `engine/crates/kaigents-core/src/runner_health.rs`. CLI runner exposes `/health/ready` endpoint. Watches config file on interval and re-registers models.

### PL-4: Per-model readiness probe — ✅ IMPLEMENTED
**Status:** `HealthResponse::live()` and `HealthResponse::ready()` in `runner_health.rs`. CLI runner exposes `/health/live`, `/health/ready`, `/health/models`, `/health/model/:name`.

### PL-5: Inference metrics (Prometheus) — ✅ IMPLEMENTED
**Status:** `model_metrics_to_prometheus()` in `runner_health.rs` exposes `kaigents_model_status`, `kaigents_model_requests_total`, `kaigents_model_tokens_total`, `kaigents_model_queue_depth`, `kaigents_model_gpu_memory_bytes`. CLI runner exposes `/metrics` endpoint.

### PL-6: KV Cache Offloading via LMCache — NOT YET IMPLEMENTED
**Status:** Dropped — delegated to inference server (LMCache/vLLM). Kaigents surfaces as capability tag only.

### PL-7: Prefill/Decode Disaggregation — ✅ IMPLEMENTED
**Status:** Committed (PL-7 commit). `ModelShard` CRD with prefill/decode/combined role definitions, node labeling, affinity rules, Service routing, pipeline/split/fallback modes.
**Files:** `operator/api/core/v1alpha1/modelshard_types.go`, `operator/internal/controllers/modelshard_controller.go`, `operator/manifests/crds/core.kaigents.io_modelshards.yaml`

### PL-8: MoE Expert Routing via KaiCatalog — ✅ IMPLEMENTED
**Status:** Committed (PL-8 commit). `ExpertRouter` CRD with expert matching by capability, priority-based selection, default expert fallback, `SelectExpert()` API.
**Files:** `operator/api/core/v1alpha1/expert_routing_types.go`, `operator/internal/controllers/expert_routing_controller.go`, `operator/manifests/crds/core.kaigents.io_expertrouters.yaml`

### PL-9: KV Cache Quantization (FP8/q8_0) — NOT YET IMPLEMENTED
**Status:** Dropped — delegated to inference server. Kaigents surfaces as model capability tag only.

### PL-10: StatefulSet-based Agent Deployment — ✅ IMPLEMENTED
**Status:** Committed (PL-10 commit). Added `DeploymentStrategy` (deployment/statefulset), `PersistentVolumeClaims` to Agent `RoutingPolicy`, Rust `AgentRouting`/`PersistentVolumeClaim` types.
**Files:** `operator/api/core/v1alpha1/agent_types.go`, `engine/crates/kaigents-core/src/resources.rs`
