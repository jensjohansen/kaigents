//! File: engine/crates/kaigents-core/src/runner_health.rs
//! Purpose: Runner health checks, model state tracking, and hot model swap support.
//! Product/business importance: enables K8s readiness probes and automatic model updates without pod restart.
//!
//! Copyright (c) 2026 John K Johansen
//! License: MIT (see LICENSE)

use std::collections::HashMap;
use std::fs;
use std::path::PathBuf;
use std::sync::Arc;
use std::time::{Duration, SystemTime, UNIX_EPOCH};
use tokio::sync::RwLock;
use tracing::{error, info, warn};

/// Model load status
#[derive(Debug, Clone, PartialEq)]
pub enum ModelStatus {
    Loading,
    Ready,
    Error(String),
}

/// Per-model inference metrics
#[derive(Debug, Clone)]
pub struct ModelMetrics {
    pub model_name: String,
    pub status: ModelStatus,
    pub requests_served: u64,
    pub requests_failed: u64,
    pub total_input_tokens: u64,
    pub total_output_tokens: u64,
    pub last_request_at: u64, // Unix timestamp in milliseconds
    pub queue_depth: u64,
    pub gpu_memory_bytes: u64,
}

impl ModelMetrics {
    pub fn new(model_name: String) -> Self {
        Self {
            model_name,
            status: ModelStatus::Loading,
            requests_served: 0,
            requests_failed: 0,
            total_input_tokens: 0,
            total_output_tokens: 0,
            last_request_at: 0,
            queue_depth: 0,
            gpu_memory_bytes: 0,
        }
    }

    pub fn record_success(&mut self, input_tokens: u64, output_tokens: u64) {
        self.requests_served += 1;
        self.total_input_tokens += input_tokens;
        self.total_output_tokens += output_tokens;
        self.last_request_at = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap_or_default()
            .as_millis() as u64;
    }

    pub fn record_failure(&mut self) {
        self.requests_failed += 1;
    }
}

/// Runner model state manager — tracks loaded models, supports hot swap.
pub struct RunnerStateManager {
    pub models: Arc<RwLock<HashMap<String, ModelMetrics>>>,
    pub config_file: Option<PathBuf>,
    pub config_watch_interval: Duration,
}

impl RunnerStateManager {
    pub fn new() -> Self {
        Self {
            models: Arc::new(RwLock::new(HashMap::new())),
            config_file: None,
            config_watch_interval: Duration::from_secs(10),
        }
    }

    /// Register a model with the state manager
    pub async fn register_model(&self, model_name: String, model_metrics: ModelMetrics) {
        let mut models = self.models.write().await;
        models.insert(model_name, model_metrics);
    }

    /// Get model metrics by name
    pub async fn get_model(&self, model_name: &str) -> Option<ModelMetrics> {
        let models = self.models.read().await;
        models.get(model_name).cloned()
    }

    /// Get all model names currently registered
    pub async fn list_models(&self) -> Vec<String> {
        let models = self.models.read().await;
        models.keys().cloned().collect()
    }

    /// Check if any model is ready (for readiness probe)
    pub async fn is_ready(&self) -> bool {
        let models = self.models.read().await;
        models.values().any(|m| matches!(m.status, ModelStatus::Ready))
    }

    /// Set model status to ready
    pub async fn set_model_ready(&self, model_name: &str) {
        let mut models = self.models.write().await;
        if let Some(m) = models.get_mut(model_name) {
            m.status = ModelStatus::Ready;
            info!("Model {} marked as ready", model_name);
        }
    }

    /// Set model status to error
    pub async fn set_model_error(&self, model_name: &str, error: String) {
        let mut models = self.models.write().await;
        if let Some(m) = models.get_mut(model_name) {
            m.status = ModelStatus::Error(error.clone());
            error!("Model {} error: {}", model_name, error);
        }
    }

    /// Load model config from a file (watched by hot swap)
    pub async fn load_model_config(&self, config_path: &str) -> Result<(), String> {
        let path = PathBuf::from(config_path);
        if !path.exists() {
            return Err(format!("Config file not found: {}", config_path));
        }

        let content = fs::read_to_string(&path).map_err(|e| format!("Failed to read config: {}", e))?;
        let config: serde_json::Value = serde_json::from_str(&content)
            .map_err(|e| format!("Failed to parse config JSON: {}", e))?;

        let model_name = config
            .get("modelName")
            .and_then(|v| v.as_str())
            .ok_or("Missing modelName in config")?
            .to_string();

        let model_endpoint = config
            .get("modelEndpoint")
            .and_then(|v| v.as_str())
            .map(|s| s.to_string());

        info!("Hot model swap: loading model {} from {}", model_name, config_path);

        // Register the model (hot swap — model loading happens externally via inference engine)
        let metrics = ModelMetrics::new(model_name.clone());
        self.register_model(model_name.clone(), metrics).await;

        // Mark as ready if endpoint is provided (actual loading done by inference backend)
        if model_endpoint.is_some() {
            self.set_model_ready(&model_name).await;
        }

        Ok(())
    }

    /// Start watching config file for changes (hot model swap loop)
    /// Runs in a separate task — caller should spawn with tokio::spawn
    pub fn start_config_watcher(self: &Arc<Self>) {
        let this = self.clone();
        let interval = self.config_watch_interval;

        tokio::spawn(async move {
            loop {
                tokio::time::sleep(interval).await;

                if let Some(ref config_path) = this.config_file {
                    if let Err(e) = this.load_model_config(config_path.to_str().unwrap_or_default()).await {
                        warn!("Config watch error: {}", e);
                    }
                }
            }
        });
    }
}

/// Health check response for K8s probes
#[derive(Debug, Clone)]
pub struct HealthResponse {
    pub status: String,
    pub model_name: Option<String>,
    pub model_status: Option<String>,
    pub timestamp_ms: u64,
}

impl HealthResponse {
    pub fn live() -> Self {
        Self {
            status: "alive".to_string(),
            model_name: None,
            model_status: None,
            timestamp_ms: SystemTime::now()
                .duration_since(UNIX_EPOCH)
                .unwrap_or_default()
                .as_millis() as u64,
        }
    }

    pub fn ready(manager: &RunnerStateManager) -> Self {
        let timestamp_ms = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap_or_default()
            .as_millis() as u64;

        let ready = tokio::runtime::Handle::current()
            .block_on(async { manager.is_ready().await });

        if ready {
            Self {
                status: "ready".to_string(),
                model_name: None,
                model_status: None,
                timestamp_ms,
            }
        } else {
            Self {
                status: "not_ready".to_string(),
                model_name: None,
                model_status: None,
                timestamp_ms,
            }
        }
    }

    pub fn error(_msg: String) -> Self {
        Self {
            status: "error".to_string(),
            model_name: None,
            model_status: None,
            timestamp_ms: SystemTime::now()
                .duration_since(UNIX_EPOCH)
                .unwrap_or_default()
                .as_millis() as u64,
        }
    }

    /// Serialize to JSON
    pub fn to_json(&self) -> String {
        serde_json::json!({
            "status": self.status,
            "modelName": self.model_name,
            "modelStatus": self.model_status,
            "timestampMs": self.timestamp_ms,
        })
        .to_string()
    }
}

/// Generate Prometheus-compatible metrics for model-level stats
pub fn model_metrics_to_prometheus(manager: &RunnerStateManager) -> String {
    let models = tokio::runtime::Handle::current()
        .block_on(async { manager.models.read().await });

    let mut output = String::new();

    // kaigents_model_status: 1=ready, 0=loading/error
    for (name, metrics) in models.iter() {
        let status_value = match &metrics.status {
            ModelStatus::Ready => 1.0,
            _ => 0.0,
        };
        output.push_str(&format!(
            "kaigents_model_status{{model=\"{}\"}} {}\n",
            name, status_value
        ));
    }

    // kaigents_model_requests_total
    for (name, metrics) in models.iter() {
        output.push_str(&format!(
            "kaigents_model_requests_total{{model=\"{}\",status=\"served\"}} {}\n",
            name, metrics.requests_served
        ));
        output.push_str(&format!(
            "kaigents_model_requests_total{{model=\"{}\",status=\"failed\"}} {}\n",
            name, metrics.requests_failed
        ));
    }

    // kaigents_model_tokens_total
    for (name, metrics) in models.iter() {
        output.push_str(&format!(
            "kaigents_model_tokens_total{{model=\"{}\",type=\"input\"}} {}\n",
            name, metrics.total_input_tokens
        ));
        output.push_str(&format!(
            "kaigents_model_tokens_total{{model=\"{}\",type=\"output\"}} {}\n",
            name, metrics.total_output_tokens
        ));
    }

    // kaigents_model_queue_depth
    for (name, metrics) in models.iter() {
        output.push_str(&format!(
            "kaigents_model_queue_depth{{model=\"{}\"}} {}\n",
            name, metrics.queue_depth
        ));
    }

    // kaigents_model_gpu_memory_bytes
    for (name, metrics) in models.iter() {
        output.push_str(&format!(
            "kaigents_model_gpu_memory_bytes{{model=\"{}\"}} {}\n",
            name, metrics.gpu_memory_bytes
        ));
    }

    output
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_health_live() {
        let health = HealthResponse::live();
        assert_eq!(health.status, "alive");
        assert!(health.to_json().contains("alive"));
    }

    #[tokio::test]
    async fn test_model_metrics_recording() {
        let mut m = ModelMetrics::new("test-model".to_string());
        assert_eq!(m.status, ModelStatus::Loading);

        m.record_success(100, 50);
        assert_eq!(m.requests_served, 1);
        assert_eq!(m.total_input_tokens, 100);
        assert_eq!(m.total_output_tokens, 50);

        m.record_failure();
        assert_eq!(m.requests_failed, 1);
    }

    #[tokio::test]
    async fn test_state_manager() {
        let manager = RunnerStateManager::new();
        let metrics = ModelMetrics::new("qwen3".to_string());
        manager.register_model("qwen3".to_string(), metrics).await;

        assert_eq!(manager.list_models().await, vec!["qwen3".to_string()]);
        assert!(!manager.is_ready().await);

        manager.set_model_ready("qwen3").await;
        assert!(manager.is_ready().await);

        let model = manager.get_model("qwen3").await.unwrap();
        assert_eq!(model.model_name, "qwen3");
        assert_eq!(model.status, ModelStatus::Ready);
    }
}
