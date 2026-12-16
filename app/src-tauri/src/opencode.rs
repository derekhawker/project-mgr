//! The application's client boundary for OpenCode's shared v2 background service.
use base64::{engine::general_purpose::STANDARD, Engine as _};
use reqwest::blocking::{Client, Response};
use reqwest::header::{HeaderMap, HeaderValue, AUTHORIZATION};
use serde::{Deserialize, Serialize};
use serde_json::{json, Value};
use std::collections::HashMap;
use std::ffi::OsStr;
use std::path::{Path, PathBuf};
use std::process::Command;
use std::sync::atomic::{AtomicU8, Ordering};
use std::sync::Mutex;
use std::thread;
use std::time::{Duration, Instant};

use crate::terminal::{self, TerminalManager};

#[derive(Debug, Clone, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct RuntimeInfo {
    pub executable: String,
    pub version: String,
    pub base_url: String,
}

#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct Info {
    pub version: String,
    #[serde(default)]
    pub pid: Option<u32>,
}

#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct ModelReference {
    #[serde(rename = "providerID")]
    pub provider_id: String,
    pub id: String,
}

#[derive(Debug, Clone, Deserialize, Serialize, PartialEq, Eq)]
pub struct ModelCatalogEntry {
    #[serde(rename = "providerID")]
    pub provider_id: String,
    pub id: String,
    #[serde(default)]
    pub name: Option<String>,
    #[serde(default)]
    pub enabled: bool,
    #[serde(default)]
    pub status: Option<String>,
}

const KNOWN_STALE_MODELS: &[&str] = &["opencode/exo-free"];
const MAX_SESSION_HISTORY_LIMIT: u32 = 200;

pub fn parse_model_catalog(value: Value) -> Result<Vec<ModelCatalogEntry>, String> {
    let data = value
        .get("data")
        .cloned()
        .ok_or_else(|| "invalid OpenCode response: missing data wrapper".to_owned())?;
    let entries: Vec<ModelCatalogEntry> =
        serde_json::from_value(data).map_err(|e| format!("invalid OpenCode model catalog: {e}"))?;
    Ok(entries
        .into_iter()
        .filter(|entry| {
            entry.enabled
                && entry.status.as_deref() != Some("deprecated")
                && !KNOWN_STALE_MODELS
                    .contains(&format!("{}/{}", entry.provider_id, entry.id).as_str())
        })
        .collect())
}

pub fn validate_model(catalog: &[ModelCatalogEntry], model: &ModelReference) -> Result<(), String> {
    if catalog
        .iter()
        .any(|entry| entry.provider_id == model.provider_id && entry.id == model.id)
    {
        Ok(())
    } else {
        Err(format!("The selected model `{}/{}` is not available. Choose an enabled model from the OpenCode catalog; OpenCode's default will not be used.", model.provider_id, model.id))
    }
}

#[derive(Debug, Clone, Serialize)]
pub struct CreateSessionRequest {
    pub title: String,
    pub location: Location,
    pub model: ModelReference,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub permissions: Option<Vec<PermissionRule>>,
}
#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct PermissionRule {
    pub action: String,
    pub resource: String,
    pub effect: String,
}
#[derive(Debug, Clone, Serialize)]
pub struct Location {
    pub directory: String,
}
#[derive(Debug, Clone, Serialize)]
pub struct PromptRequest {
    pub text: String,
}

#[derive(Debug, Clone, Serialize)]
pub struct PermissionReplyRequest {
    pub decision: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub message: Option<String>,
}

#[derive(Debug, Clone, Serialize)]
pub struct FormReplyRequest {
    pub answer: Value,
}

/// The cursors returned by the v2 paginated APIs.  They are deliberately
/// opaque: the server currently returns sequence-like values, but the client
/// must not interpret or manufacture them.
#[derive(Debug, Clone, Default, Deserialize, Serialize, PartialEq, Eq)]
pub struct Cursors {
    pub previous: Option<String>,
    pub next: Option<String>,
}

/// Opaque durable-log position supplied by the server.  The runtime carries
/// it across reconnects but never turns it into an application status.
#[derive(Debug, Clone, Default, Deserialize, Serialize, PartialEq, Eq)]
pub struct EventCursor {
    pub after: Option<String>,
}

#[derive(Debug, Clone, Deserialize, Serialize, PartialEq)]
#[serde(rename_all = "camelCase")]
pub struct SessionHistory {
    pub session_id: String,
    pub data: Vec<Value>,
    pub cursor: Cursors,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum InitialPromptRetryAssessment {
    SafeToSend,
    AlreadyAccepted,
    Ambiguous,
}

/// Only a completely empty history proves an initial prompt has not appeared.
/// A user message means it was accepted; any other nonempty shape is uncertain
/// and must fail closed rather than risk sending the prompt twice.
pub fn assess_initial_prompt_retry(messages: &[Value]) -> InitialPromptRetryAssessment {
    if messages.is_empty() {
        return InitialPromptRetryAssessment::SafeToSend;
    }
    if messages
        .iter()
        .any(|message| message.get("type").and_then(Value::as_str) == Some("user"))
    {
        return InitialPromptRetryAssessment::AlreadyAccepted;
    }
    InitialPromptRetryAssessment::Ambiguous
}

#[derive(Debug, Clone, Deserialize, Serialize, PartialEq, Eq)]
pub struct ActiveSession {
    #[serde(rename(serialize = "kind", deserialize = "type"))]
    pub kind: String,
}

#[derive(Debug, Clone, Deserialize, Serialize, PartialEq)]
#[serde(rename_all = "camelCase")]
pub struct SessionStatus {
    pub session_id: String,
    pub active: Option<ActiveSession>,
    #[serde(default)]
    pub outcome: Option<String>,
    pub application_status: SessionApplicationStatus,
}

/// Application status is intentionally derived from several independent v2
/// signals. In particular, an absent entry in `/session/active` is not proof
/// that a turn completed.
#[derive(Debug, Clone, Copy, Deserialize, Serialize, PartialEq, Eq)]
#[serde(rename_all = "camelCase")]
pub enum SessionApplicationStatus {
    Starting,
    Running,
    WaitingForInput,
    Idle,
    Retrying,
    ReadyForReview,
    Reconnecting,
    Unknown,
    Failed,
}

#[derive(Debug, Clone, Default)]
pub struct SessionEvidence<'a> {
    pub starting: bool,
    pub reconnecting: bool,
    pub active: Option<&'a ActiveSession>,
    pub outcome: Option<&'a str>,
    pub permissions: &'a [Value],
    pub forms: &'a [Value],
    pub history: &'a [Value],
    pub events: &'a [Value],
    pub durable_log_empty: Option<bool>,
}

pub fn classify_session_status(evidence: SessionEvidence<'_>) -> SessionApplicationStatus {
    if evidence.starting {
        return SessionApplicationStatus::Starting;
    }
    let event_status = latest_session_event_status(evidence.events);
    let latest_execution = latest_execution_status(evidence.events);
    if matches!(event_status, Some("failed" | "interrupted")) {
        return SessionApplicationStatus::Failed;
    }
    // Durable execution lifecycle is ordered and per-session, unlike the
    // session outcome snapshot which may still describe an earlier turn.
    // Only a lifecycle later in that ordered log can supersede the outcome.
    if matches!(evidence.outcome, Some("failed" | "error" | "interrupted"))
        && !matches!(latest_execution, Some("started" | "succeeded"))
        && !(evidence.active.is_some()
            && evidence.durable_log_empty.unwrap_or(evidence.events.is_empty()))
    {
        return SessionApplicationStatus::Failed;
    }
    if !evidence.permissions.is_empty() || !evidence.forms.is_empty() {
        return SessionApplicationStatus::WaitingForInput;
    }
    match event_status {
        Some("failed" | "interrupted") => return SessionApplicationStatus::Failed,
        Some("running") => return SessionApplicationStatus::Running,
        Some("retry") => return SessionApplicationStatus::Retrying,
        _ => {}
    }
    // The active-session snapshot is current; successful outcomes/history may
    // belong to a prior turn and must not hide a newly running follow-up.
    if evidence.active.is_some() {
        return SessionApplicationStatus::Running;
    }
    match event_status {
        Some("succeeded") if !evidence.history.is_empty() => {
            return SessionApplicationStatus::ReadyForReview;
        }
        Some("succeeded") => return SessionApplicationStatus::Unknown,
        _ => {}
    }
    if matches!(
        evidence.outcome,
        Some("succeeded" | "success" | "completed")
    ) && !evidence.history.is_empty()
    {
        return SessionApplicationStatus::ReadyForReview;
    }
    if event_status == Some("idle") {
        return SessionApplicationStatus::Idle;
    }
    if evidence.reconnecting {
        return SessionApplicationStatus::Reconnecting;
    }
    // An inactive session with no completion evidence is deliberately not
    // promoted to ReadyForReview.
    SessionApplicationStatus::Unknown
}

fn latest_execution_status(events: &[Value]) -> Option<&'static str> {
    events.iter().rev().find_map(|event| match event_kind(event)? {
        "session.execution.started" => Some("started"),
        "session.execution.succeeded" => Some("succeeded"),
        "session.execution.failed" | "session.execution.interrupted" => Some("failed"),
        _ => None,
    })
}

fn session_event_status(event: &Value) -> Option<&'static str> {
    let event = event
        .get("payload")
        .or_else(|| event.get("event"))
        .unwrap_or(event);
    let kind = event.get("type")?.as_str()?;
    let properties = event
        .get("properties")
        .or_else(|| event.get("data"))
        .unwrap_or(event);
    match kind {
        "session.execution.started" => Some("running"),
        "session.execution.succeeded" => Some("succeeded"),
        "session.execution.failed" => Some("failed"),
        "session.execution.interrupted" => Some("interrupted"),
        "session.idle" => Some("idle"),
        "session.status" => match properties.get("status")?.get("type")?.as_str()? {
            "busy" => Some("running"),
            "idle" => Some("idle"),
            "retry" => Some("retry"),
            _ => None,
        },
        _ => None,
    }
}

fn latest_session_event_status(events: &[Value]) -> Option<&'static str> {
    let execution = events.iter().enumerate().rev().find_map(|(index, event)| {
        let status = match session_event_status(event)? {
            "succeeded" | "failed" | "interrupted" => session_event_status(event)?,
            "running" if event_kind(event) == Some("session.execution.started") => "started",
            _ => return None,
        };
        Some((index, status))
    });
    let activity = events.iter().enumerate().rev().find_map(|(index, event)| {
        let status = session_event_status(event)?;
        matches!(status, "running" | "idle" | "retry").then_some((index, status))
    });
    // Unsequenced status/activity events cannot overturn an ordered terminal
    // lifecycle. A later durable execution start can, and then its activity
    // remains meaningful (for example, busy/retry while that turn runs).
    if let (Some((execution_index, "failed" | "interrupted" | "succeeded")), Some((activity_index, _))) =
        (execution, activity)
    {
        let execution_event = &events[execution_index];
        let activity_event = &events[activity_index];
        let later_start = activity_index > execution_index
            && events[execution_index + 1..=activity_index]
                .iter()
                .any(|event| event_kind(event) == Some("session.execution.started"));
        if !later_start
            && durable_sequence(execution_event).is_some()
            && durable_sequence(activity_event).is_none()
        {
            return execution.map(|(_, status)| status);
        }
    }
    match (execution, activity) {
        (
            Some((execution_index, "succeeded" | "failed" | "interrupted")),
            Some((activity_index, "running" | "retry")),
        ) if activity_index > execution_index =>
        {
            activity.map(|(_, status)| status)
        }
        (Some((_, "succeeded")), _) => Some("succeeded"),
        (Some((_, "failed")), _) => Some("failed"),
        (Some((_, "interrupted")), _) => Some("interrupted"),
        (Some((execution_index, "started")), Some((activity_index, status)))
            if activity_index > execution_index =>
        {
            Some(status)
        }
        (Some((_, "started")), _) => Some("running"),
        (_, Some((_, status))) => Some(status),
        _ => None,
    }
}

fn event_kind(event: &Value) -> Option<&str> {
    event
        .get("payload")
        .or_else(|| event.get("event"))
        .unwrap_or(event)
        .get("type")?
        .as_str()
}

fn durable_sequence(event: &Value) -> Option<(&str, u64)> {
    let event = event
        .get("payload")
        .or_else(|| event.get("event"))
        .unwrap_or(event);
    let durable = event.get("durable")?;
    let aggregate = durable.get("aggregateID")?.as_str()?;
    let seq = durable.get("seq")?;
    let seq = seq.as_u64().or_else(|| seq.as_str()?.parse().ok())?;
    Some((aggregate, seq))
}

fn order_and_deduplicate_durable_events(events: &mut Vec<Value>) {
    // Deduplicate by aggregate sequence, then reorder only the slots belonging
    // to each aggregate. Legacy and other-aggregate events retain their slots.
    let mut seen = std::collections::HashSet::new();
    events.retain(|event| durable_sequence(event).is_none_or(|key| seen.insert((key.0.to_owned(), key.1))));
    let mut positions_by_aggregate: std::collections::HashMap<String, Vec<usize>> =
        std::collections::HashMap::new();
    for (index, event) in events.iter().enumerate() {
        if let Some((aggregate, _)) = durable_sequence(event) {
            positions_by_aggregate.entry(aggregate.to_owned()).or_default().push(index);
        }
    }
    for positions in positions_by_aggregate.values() {
        let mut ordered: Vec<Value> = positions.iter().map(|&index| events[index].clone()).collect();
        ordered.sort_by_key(|event| durable_sequence(event).map(|(_, seq)| seq));
        for (&index, event) in positions.iter().zip(ordered) {
            events[index] = event;
        }
    }
}

fn is_stale_durable_event(event: &Value, events: &[Value]) -> bool {
    let Some((aggregate, seq)) = durable_sequence(event) else {
        return false;
    };
    events.iter().filter_map(durable_sequence)
        .any(|(existing_aggregate, existing_seq)| existing_aggregate == aggregate && existing_seq >= seq)
}

fn append_current_durable_event(events: &mut Vec<Value>, current_event: Option<&Value>) -> bool {
    if let Some(event) = current_event {
        if !is_stale_durable_event(event, events) {
            events.push(event.clone());
            order_and_deduplicate_durable_events(events);
            return true;
        }
    }
    false
}

fn apply_current_session_event(
    classified: SessionApplicationStatus,
    current_event: Option<&Value>,
    has_pending_input: bool,
    is_active: bool,
) -> SessionApplicationStatus {
    if !is_active
        && !has_pending_input
        && current_event
            .and_then(session_event_status)
            .is_some_and(|event_status| event_status == "idle")
        && matches!(
            classified,
            SessionApplicationStatus::Running | SessionApplicationStatus::Retrying
        )
    {
        SessionApplicationStatus::Idle
    } else {
        classified
    }
}

#[derive(Debug, Clone, Deserialize, Serialize, PartialEq)]
#[serde(rename_all = "camelCase")]
pub struct SessionReconciliation {
    pub session_id: String,
    pub cursor: Option<String>,
    pub history: SessionHistory,
    pub active: Option<ActiveSession>,
    pub permissions: Vec<Value>,
    pub forms: Vec<Value>,
    pub durable_events: Vec<Value>,
    pub status: SessionApplicationStatus,
}

#[derive(Debug, Clone, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct PendingInputs {
    pub session_id: String,
    pub permissions: Vec<Value>,
    pub forms: Vec<Value>,
}

struct Server {
    info: RuntimeInfo,
    _password: String,
    client: Client,
}

#[derive(Deserialize)]
struct ServiceRegistration {
    url: String,
    version: Option<String>,
    pid: u32,
    password: Option<String>,
}
pub struct Runtime {
    server: Mutex<Option<Server>>,
    pub(crate) terminals: TerminalManager,
    // 0 is running, 1 is shutting down.  This is intentionally independent
    // of the server mutex: commands must be rejected while shutdown waits for
    // children, rather than racing a newly-created server into existence.
    lifecycle: AtomicU8,
    // Serializes the lifecycle decision with every operation which can create
    // a server or PTY.  The atomic flag alone still allowed shutdown to slip
    // between the check and child registration.
    lifecycle_gate: Mutex<()>,
}

impl Default for Runtime {
    fn default() -> Self {
        Self::new()
    }
}
impl Runtime {
    pub fn new() -> Self {
        Self {
            server: Mutex::new(None),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        }
    }

    pub fn is_shutting_down(&self) -> bool {
        self.lifecycle.load(Ordering::Acquire) != 0
    }

    fn ensure_running(&self) -> Result<(), String> {
        if self.is_shutting_down() {
            Err("OpenCode runtime is shutting down; command rejected".to_owned())
        } else {
            Ok(())
        }
    }

    pub fn ensure_started(&self) -> Result<RuntimeInfo, String> {
        let _gate = self
            .lifecycle_gate
            .lock()
            .map_err(|_| "OpenCode lifecycle lock is poisoned".to_owned())?;
        self.ensure_started_locked()
    }

    fn ensure_started_locked(&self) -> Result<RuntimeInfo, String> {
        self.ensure_running()?;
        let mut slot = self
            .server
            .lock()
            .map_err(|_| "OpenCode runtime lock is poisoned".to_owned())?;
        if let Some(server) = slot.as_mut() {
            return Ok(server.info.clone());
        }
        let executable = resolve_opencode()?;
        let cli_version = validate_help(&executable)?;
        validate_shared_service_support(&executable)?;
        let state_dir = opencode_state_dir(&executable)?;
        let registration = discover_or_start_service(&executable, &state_dir, HEALTH_TIMEOUT)?;
        let base_url = validate_local_service_url(&registration.url)?;
        let client = api_client_optional(registration.password.as_deref())?;
        let info = get_json::<Info>(&client, &format!("{base_url}/api/info")).map_err(|error| {
            format!("could not connect to the registered OpenCode service: {error}")
        })?;
        require_v2(&info.version)
            .map_err(|error| format!("registered OpenCode service is incompatible: {error}"))?;
        if registration
            .version
            .as_deref()
            .is_some_and(|version| version != info.version)
        {
            return Err(
                "registered OpenCode service version does not match its API version".into(),
            );
        }
        let result = RuntimeInfo {
            executable: executable.display().to_string(),
            version: format!("{cli_version} · shared server {}", info.version),
            base_url,
        };
        *slot = Some(Server {
            info: result.clone(),
            _password: registration.password.unwrap_or_default(),
            client,
        });
        Ok(result)
    }

    pub fn info(&self) -> Result<Info, String> {
        let (client, url) = self.client_url()?;
        get_json(&client, &format!("{url}/api/info"))
    }
    pub fn models(&self) -> Result<Value, String> {
        let (client, url) = self.client_url()?;
        // Keep the server response intact at this boundary.  The catalog
        // parser owns the API envelope and filtering rules used by callers
        // that select a model.
        get_value(&client, &format!("{url}/api/model"))
    }
    fn catalog(&self) -> Result<Vec<ModelCatalogEntry>, String> {
        parse_model_catalog(self.models()?)
    }
    pub fn enabled_models(&self) -> Result<Vec<ModelCatalogEntry>, String> {
        self.catalog()
    }
    pub fn create_session(
        &self,
        title: &str,
        directory: &Path,
        model: ModelReference,
    ) -> Result<Value, String> {
        self.create_session_with_permissions(title, directory, model, None)
    }

    /// Create a proposal-only session with every OpenCode tool permission denied.
    pub fn create_ticket_proposal_session(
        &self,
        title: &str,
        directory: &Path,
        model: ModelReference,
    ) -> Result<Value, String> {
        self.create_session_with_permissions(
            title,
            directory,
            model,
            Some(vec![PermissionRule {
                action: "*".into(),
                resource: "*".into(),
                effect: "deny".into(),
            }]),
        )
    }

    /// Permit only direct, read-only web tools; deny Code Mode, shell,
    /// filesystem tools, delegation, and all other permission actions.
    pub fn create_ticket_research_proposal_session(
        &self,
        title: &str,
        directory: &Path,
        model: ModelReference,
    ) -> Result<Value, String> {
        self.create_session_with_permissions(title, directory, model, Some(ticket_research_permissions()))
    }

    fn create_session_with_permissions(
        &self,
        title: &str,
        directory: &Path,
        model: ModelReference,
        permissions: Option<Vec<PermissionRule>>,
    ) -> Result<Value, String> {
        if !directory.is_absolute() {
            return Err(format!(
                "OpenCode session directory must be absolute: {}",
                directory.display()
            ));
        }
        validate_model(&self.catalog()?, &model)?;
        let (client, url) = self.client_url()?;
        let body = CreateSessionRequest {
            title: title.to_owned(),
            location: Location {
                directory: directory.to_string_lossy().into_owned(),
            },
            model,
            permissions,
        };
        post_data_value(&client, &format!("{url}/api/session"), &body)
    }

    /// Submit a one-off proposal prompt and collect its completed assistant text.
    /// Unlike `/generate`, `/prompt` works with the configured model provider; the
    /// caller owns and must delete the temporary session afterward.
    pub fn prompt_session_text(&self, id: &str, prompt: &str) -> Result<String, String> {
        self.prompt_session_text_with_tools(id, prompt, false)
    }

    pub fn prompt_research_session_text(&self, id: &str, prompt: &str) -> Result<String, String> {
        self.prompt_research_session_text_with_progress(id, prompt, |_, _, _| {})
    }

    pub fn prompt_research_session_text_with_progress(&self, id: &str, prompt: &str, mut progress: impl FnMut(&str, &str, &str)) -> Result<String, String> {
        self.prompt_session_text_collect(id, prompt, true, &mut progress)
    }

    fn prompt_session_text_with_tools(&self, id: &str, prompt: &str, allow_tools: bool) -> Result<String, String> {
        self.prompt_session_text_collect(id, prompt, allow_tools, &mut |_, _, _| {})
    }

    fn prompt_session_text_collect(&self, id: &str, prompt: &str, allow_tools: bool, progress: &mut impl FnMut(&str, &str, &str)) -> Result<String, String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        let submitted = post_data_value(
            &client,
            &format!("{url}/api/session/{id}/prompt"),
            &PromptRequest {
                text: prompt.to_owned(),
            },
        )?;
        let prompt_id = submitted.get("id").and_then(Value::as_str)
            .ok_or("OpenCode returned a prompt without an ID.")?;

        let deadline = std::time::Instant::now() + Duration::from_secs(120);
        let mut observed = std::collections::HashMap::new();
        loop {
            if allow_tools {
                let pending = self.pending_inputs(&id)?;
                proposal_poll_check(&pending, std::time::Instant::now() >= deadline)?;
            }
            let messages =
                get_data_value(&client, &format!("{url}/api/session/{id}/message?order=desc&limit=20"))?;
            if allow_tools {
                observe_proposal_tools(&messages, &mut observed, progress);
            }
            let items = messages.as_array().ok_or("OpenCode returned an invalid session message list.")?;
            // Messages are newest first. Do not consider an earlier turn while
            // the submitted prompt is still queued or its answer is pending.
            let completed = if allow_tools {
                completed_assistant_text_with_tools(&messages, true)?
            } else if let Some(boundary) = items.iter().position(|message| {
                message.get("type").and_then(Value::as_str) == Some("user")
                    && message.get("id").and_then(Value::as_str) == Some(prompt_id)
            }) {
                completed_assistant_text_with_tools(&Value::Array(items[..boundary].to_vec()), allow_tools)?
            } else {
                None
            };
            if let Some(text) = completed {
                return generated_session_text(&json!({"text": text}));
            }
            if std::time::Instant::now() >= deadline {
                return Err("OpenCode did not finish generating a ticket proposal in time.".into());
            }
            std::thread::sleep(Duration::from_millis(250));
        }
    }

    /// Submit a persistent session prompt without waiting for generated output.
    /// This lets a ticket investigation run without opening its TUI.
    pub fn submit_session_prompt(&self, id: &str, prompt: &str) -> Result<(), String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        post_data_value(
            &client,
            &format!("{url}/api/session/{id}/prompt"),
            &PromptRequest {
                text: prompt.to_owned(),
            },
        )
        .map(|_| ())
    }

    /// Delete a temporary proposal session after capturing its result.
    pub fn delete_session(&self, id: &str) -> Result<(), String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        checked(
            client
                .delete(format!("{url}/api/session/{id}"))
                .send()
                .map_err(|error| error.to_string())?,
        )
        .map(|_| ())
    }

    /// Returns `false` only when OpenCode confirms that the session does not
    /// exist. Network, authentication, and other API failures remain errors.
    pub fn session_exists(&self, id: &str) -> Result<bool, String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        session_exists_at(&client, &url, &id)
    }
    pub fn session_directory(&self, id: &str) -> Result<PathBuf, String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        let session = get_data_value(&client, &format!("{url}/api/session/{id}"))?;
        let directory = session
            .pointer("/location/directory")
            .and_then(Value::as_str)
            .ok_or("invalid OpenCode session response: missing location directory")?;
        let directory = PathBuf::from(directory);
        if !directory.is_absolute() {
            return Err("OpenCode session directory is not absolute".into());
        }
        Ok(directory)
    }
    pub fn set_session_model(&self, id: &str, model: ModelReference) -> Result<(), String> {
        validate_model(&self.catalog()?, &model)?;
        let (client, url) = self.client_url()?;
        post_empty(
            &client,
            &format!("{url}/api/session/{id}/model"),
            &json!({"model": model}),
        )
    }
    pub fn prompt(&self, id: &str, text: &str) -> Result<(), String> {
        let (client, url) = self.client_url()?;
        post_empty(
            &client,
            &format!("{url}/api/session/{id}/prompt"),
            &PromptRequest {
                text: text.to_owned(),
            },
        )
    }

    /// Stores durable model-visible context for one exact OpenCode session.
    pub fn set_instruction_entry(&self, id: &str, key: &str, value: &str) -> Result<(), String> {
        let id = validate_session_id(id)?;
        if key.is_empty()
            || !key
                .chars()
                .all(|c| c.is_ascii_alphanumeric() || c == '-' || c == '_')
        {
            return Err("Invalid OpenCode instruction entry key".into());
        }
        let (client, url) = self.client_url()?;
        set_instruction_entry_at(&client, &url, &id, key, value)
    }

    /// Permit this session's native file tools to use the Workspace ticket directory.
    pub fn allow_ticket_directory(&self, id: &str, directory: &Path) -> Result<(), String> {
        let id = validate_session_id(id)?;
        let directory = directory.canonicalize().map_err(|e| e.to_string())?;
        let path = directory
            .to_str()
            .ok_or("Ticket directory is not valid UTF-8")?;
        if path.contains(['*', '?']) {
            return Err("Ticket directory cannot contain permission wildcard characters".into());
        }
        let (client, url) = self.client_url()?;
        allow_directory_at(&client, &url, &id, path)
    }

    /// Allow investigation sessions to read ticket files without granting edit access.
    pub fn allow_ticket_directory_read_only(
        &self,
        id: &str,
        directory: &Path,
    ) -> Result<(), String> {
        let id = validate_session_id(id)?;
        let directory = directory
            .canonicalize()
            .map_err(|error| error.to_string())?;
        let path = directory
            .to_str()
            .ok_or("Ticket directory is not valid UTF-8")?;
        if path.contains(['*', '?']) {
            return Err("Ticket directory cannot contain permission wildcard characters".into());
        }
        let (client, url) = self.client_url()?;
        allow_directory_actions_at(&client, &url, &id, path, &["external_directory", "read"])
    }
    pub fn generate_session_text(&self, id: &str, prompt: &str) -> Result<String, String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        let response = post_data_value(
            &client,
            &format!("{url}/api/session/{id}/generate"),
            &json!({"prompt": prompt}),
        )?;
        generated_session_text(&response)
    }
    pub fn reply_permission(
        &self,
        session_id: &str,
        request_id: &str,
        decision: &str,
        message: Option<&str>,
    ) -> Result<(), String> {
        let id = validate_session_id(session_id)?;
        let request_id = validate_request_id(request_id)?;
        let (client, url) = self.client_url()?;
        post_empty(
            &client,
            &format!("{url}/api/session/{id}/permission/{request_id}/reply"),
            &PermissionReplyRequest {
                decision: decision.to_owned(),
                message: message.map(str::to_owned),
            },
        )
    }
    pub fn reply_form(&self, session_id: &str, form_id: &str, answer: Value) -> Result<(), String> {
        let id = validate_session_id(session_id)?;
        let form_id = validate_request_id(form_id)?;
        let (client, url) = self.client_url()?;
        post_empty(
            &client,
            &format!("{url}/api/session/{id}/form/{form_id}/reply"),
            &FormReplyRequest { answer },
        )
    }
    pub fn cancel_form(&self, session_id: &str, form_id: &str) -> Result<(), String> {
        let id = validate_session_id(session_id)?;
        let form_id = validate_request_id(form_id)?;
        let (client, url) = self.client_url()?;
        delete_empty(&client, &format!("{url}/api/session/{id}/form/{form_id}"))
    }
    pub fn session_history(
        &self,
        id: &str,
        order: &str,
        limit: u32,
    ) -> Result<SessionHistory, String> {
        let id = validate_session_id(id)?;
        let limit = limit.clamp(1, MAX_SESSION_HISTORY_LIMIT);
        let (client, url) = self.client_url()?;
        let value = get_data_with_cursor(
            &client,
            &format!("{url}/api/session/{id}/message"),
            &["order", order, "limit", &limit.to_string()],
        )?;
        Ok(SessionHistory {
            session_id: id,
            data: value.0,
            cursor: value.1,
        })
    }
    /// Cursor pages preserve their initial order; OpenCode forbids sending
    /// `order` together with a cursor. Require its pagination envelope here so
    /// callers that need a complete history can fail closed.
    pub fn session_history_page(&self, id: &str, cursor: Option<&str>, limit: u32) -> Result<SessionHistory, String> {
        let id = validate_session_id(id)?;
        let limit = limit.clamp(1, MAX_SESSION_HISTORY_LIMIT).to_string();
        let (client, url) = self.client_url()?;
        let params = match cursor {
            Some(cursor) => vec!["cursor", cursor, "limit", limit.as_str()],
            None => vec!["order", "desc", "limit", limit.as_str()],
        };
        let (data, cursor) = get_data_with_cursor_required(&client, &format!("{url}/api/session/{id}/message"), &params)?;
        Ok(SessionHistory { session_id: id, data, cursor })
    }
    pub fn active_sessions(&self) -> Result<HashMap<String, ActiveSession>, String> {
        let (client, url) = self.client_url()?;
        get_data_value(&client, &format!("{url}/api/session/active")).and_then(|value| {
            serde_json::from_value(value).map_err(|e| format!("invalid OpenCode response: {e}"))
        })
    }
    /// Connects to OpenCode's volatile event stream. The caller owns reconnect
    /// policy and must subscribe before taking an active-session snapshot.
    pub fn connect_event_stream(&self) -> Result<Response, String> {
        let info = self.ensure_started()?;
        let password = self
            .server
            .lock()
            .map_err(|_| "OpenCode runtime lock is poisoned".to_owned())?
            .as_ref()
            .expect("server just started")
            ._password
            .clone();
        let client = api_client_stream(&password)?;
        checked(
            client
                .get(format!("{}/api/event", info.base_url))
                .header("accept", "text/event-stream")
                .send()
                .map_err(|error| error.to_string())?,
        )
    }
    pub fn session_status(&self, id: &str) -> Result<SessionStatus, String> {
        let id = validate_session_id(id)?;
        let active = self.active_sessions()?.remove(&id);
        let application_status = if active.is_some() {
            SessionApplicationStatus::Running
        } else {
            SessionApplicationStatus::Unknown
        };
        Ok(SessionStatus {
            session_id: id,
            active,
            outcome: None,
            application_status,
        })
    }
    pub fn permissions(&self, id: &str) -> Result<Vec<Value>, String> {
        self.session_pending(id, "permission")
    }
    pub fn forms(&self, id: &str) -> Result<Vec<Value>, String> {
        self.session_pending(id, "form")
    }
    pub fn pending_inputs(&self, id: &str) -> Result<PendingInputs, String> {
        let id = validate_session_id(id)?;
        Ok(PendingInputs {
            session_id: id.clone(),
            permissions: self.permissions(&id)?,
            forms: self.forms(&id)?,
        })
    }
    pub fn durable_session_events(
        &self,
        id: &str,
        cursor: Option<&str>,
        follow: bool,
    ) -> Result<Vec<Value>, String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        let mut query = vec![("follow", follow.to_string())];
        if let Some(cursor) = cursor {
            query.push(("after", cursor.to_owned()));
        }
        let response = checked(
            client
                .get(format!("{url}/api/experimental/session/{id}/log"))
                .query(&query)
                .send()
                .map_err(|e| e.to_string())?,
        )?;
        parse_sse(response)
    }

    fn durable_session_events_with_cursor(
        &self,
        id: &str,
        cursor: Option<&str>,
        follow: bool,
    ) -> Result<(Vec<Value>, Option<String>), String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        let mut query = vec![("follow", follow.to_string())];
        if let Some(cursor) = cursor {
            query.push(("after", cursor.to_owned()));
        }
        let response = checked(
            client
                .get(format!("{url}/api/experimental/session/{id}/log"))
                .query(&query)
                .send()
                .map_err(|e| e.to_string())?,
        )?;
        parse_sse_with_cursor(response)
    }
    pub fn reconcile_session(
        &self,
        id: &str,
        cursor: Option<&str>,
    ) -> Result<SessionReconciliation, String> {
        let id = validate_session_id(id)?;
        let active = self.active_sessions()?.remove(&id);
        self.reconcile_session_with_active(&id, cursor, active)
    }
    pub fn reconcile_session_with_active(
        &self,
        id: &str,
        cursor: Option<&str>,
        active: Option<ActiveSession>,
    ) -> Result<SessionReconciliation, String> {
        self.reconcile_session_with_active_and_event(id, cursor, active, None)
    }
    pub fn reconcile_session_with_event(
        &self,
        id: &str,
        cursor: Option<&str>,
        event: &Value,
    ) -> Result<SessionReconciliation, String> {
        let id = validate_session_id(id)?;
        let active = self.active_sessions()?.remove(&id);
        self.reconcile_session_with_active_and_event(&id, cursor, active, Some(event))
    }
    fn reconcile_session_with_active_and_event(
        &self,
        id: &str,
        cursor: Option<&str>,
        mut active: Option<ActiveSession>,
        current_event: Option<&Value>,
    ) -> Result<SessionReconciliation, String> {
        let id = validate_session_id(id)?;
        // Reconciliation only needs to know whether any history exists to
        // distinguish a completed, empty session from one with output.
        let history = self.session_history(&id, "asc", 1)?;
        let outcome = self.session_outcome(&id)?;
        let permissions = self.permissions(&id)?;
        let forms = self.forms(&id)?;
        let (mut durable_events, next_cursor) =
            self.durable_session_events_with_cursor(&id, cursor, false)?;
        // The SSE callback can arrive after the durable log has advanced. A
        // durable aggregate sequence is the ordering authority; never let an
        // older callback overwrite a later lifecycle event.
        order_and_deduplicate_durable_events(&mut durable_events);
        let durable_log_empty = durable_events.is_empty();
        let accepted_current_event =
            append_current_durable_event(&mut durable_events, current_event);
        // Active-session and outcome snapshots are fetched independently. If
        // an initially active session plus an empty log would clear a failed
        // outcome, refresh the snapshot once after the log read to avoid
        // masking a failure that landed between those requests.
        if active.is_some()
            && outcome
                .as_deref()
                .is_some_and(|outcome| matches!(outcome, "failed" | "error" | "interrupted"))
            && durable_log_empty
        {
            active = self.active_sessions()?.remove(&id);
        }
        let classified_status = classify_session_status(SessionEvidence {
            active: active.as_ref(),
            outcome: outcome.as_deref(),
            permissions: &permissions,
            forms: &forms,
            history: &history.data,
            events: &durable_events,
            durable_log_empty: Some(durable_log_empty),
            ..Default::default()
        });
        let status = apply_current_session_event(
            classified_status,
            accepted_current_event.then_some(current_event).flatten(),
            !permissions.is_empty() || !forms.is_empty(),
            active.is_some(),
        );
        Ok(SessionReconciliation {
            session_id: id,
            cursor: next_cursor.or_else(|| cursor.map(str::to_owned)),
            history,
            active,
            permissions,
            forms,
            durable_events,
            status,
        })
    }
    fn session_outcome(&self, id: &str) -> Result<Option<String>, String> {
        let id = validate_session_id(id)?;
        let (client, url) = self.client_url()?;
        let session = get_data_value(&client, &format!("{url}/api/session/{id}"))?;
        Ok(session
            .get("outcome")
            .and_then(Value::as_str)
            .map(str::to_owned))
    }
    fn session_pending(&self, id: &str, route: &str) -> Result<Vec<Value>, String> {
        let (client, url) = self.client_url()?;
        let id = validate_session_id(id)?;
        let value = get_data_value(&client, &format!("{url}/api/session/{id}/{route}"))?;
        serde_json::from_value(value).map_err(|e| format!("invalid OpenCode response: {e}"))
    }
    pub fn shutdown(&self) {
        let Ok(_gate) = self.lifecycle_gate.lock() else {
            return;
        };
        if self
            .lifecycle
            .compare_exchange(0, 1, Ordering::AcqRel, Ordering::Acquire)
            .is_err()
        {
            return;
        }
        self.terminals.shutdown();
        if let Ok(mut slot) = self.server.lock() {
            // The OpenCode CLI owns the shared background service. Dropping
            // our client and credential must not stop it for other clients.
            slot.take();
        }
    }

    pub fn attach_terminal(
        &self,
        app: tauri::AppHandle,
        session_id: &str,
        directory: &Path,
    ) -> Result<(), String> {
        let _gate = self
            .lifecycle_gate
            .lock()
            .map_err(|_| "OpenCode lifecycle lock is poisoned".to_owned())?;
        let _ = self.ensure_started_locked()?;
        self.ensure_running()?;
        let (executable, base_url, password) = {
            let slot = self
                .server
                .lock()
                .map_err(|_| "OpenCode runtime lock is poisoned".to_owned())?;
            let server = slot
                .as_ref()
                .ok_or_else(|| "OpenCode server is unavailable".to_owned())?;
            (
                server.info.executable.clone(),
                server.info.base_url.clone(),
                server._password.clone(),
            )
        };
        self.terminals.attach(
            app,
            Path::new(&executable),
            &base_url,
            &password,
            session_id,
            directory,
        )
    }

    pub fn start_repository_tool(
        &self,
        app: tauri::AppHandle,
        terminal_id: &str,
        executable: &Path,
        args: &[String],
        directory: &Path,
    ) -> Result<(), String> {
        self.ensure_running()?;
        self.terminals.spawn_command(
            app,
            terminal_id,
            executable,
            args,
            directory,
            &[
                ("TERM".into(), "xterm-256color".into()),
                ("COLORTERM".into(), "truecolor".into()),
            ],
        )
    }

    pub fn restore_terminal(
        &self,
        app: tauri::AppHandle,
        session_id: &str,
        directory: &Path,
    ) -> Result<(), String> {
        if self.terminal_attached(session_id) {
            return Ok(());
        }
        self.attach_terminal(app, session_id, directory)?;
        self.wait_for_terminal_ready(session_id)
    }

    pub fn restart_exited_terminal(
        &self,
        app: tauri::AppHandle,
        session_id: &str,
        directory: &Path,
    ) -> Result<(), String> {
        self.ensure_running()?;
        self.terminals.prepare_restart(session_id)?;
        self.attach_terminal(app, session_id, directory)?;
        self.wait_for_terminal_ready(session_id)
    }

    pub fn write_terminal(&self, session_id: &str, data: &str) -> Result<(), String> {
        self.ensure_running()?;
        self.terminals.write(session_id, data)
    }

    pub fn resize_terminal(&self, session_id: &str, cols: u16, rows: u16) -> Result<(), String> {
        self.ensure_running()?;
        self.terminals.resize(session_id, cols, rows)
    }

    pub fn cleanup_terminal(&self, session_id: &str) -> Result<(), String> {
        self.ensure_running()?;
        self.terminals.cleanup(session_id)
    }

    pub fn replay_terminal(&self, session_id: &str) -> terminal::TerminalAttachResult {
        self.terminals.replay(session_id)
    }

    pub fn wait_for_terminal_ready(&self, session_id: &str) -> Result<(), String> {
        self.ensure_running()?;
        self.terminals.wait_until_ready(session_id)
    }

    pub fn terminal_attached(&self, session_id: &str) -> bool {
        self.terminals.is_attached(session_id)
    }

    pub fn terminal_exited(&self, session_id: &str) -> bool {
        self.terminals.is_exited(session_id)
    }
    fn client_url(&self) -> Result<(Client, String), String> {
        let info = self.ensure_started()?;
        let slot = self
            .server
            .lock()
            .map_err(|_| "OpenCode runtime lock is poisoned".to_owned())?;
        Ok((
            slot.as_ref().expect("server just started").client.clone(),
            info.base_url,
        ))
    }
}

fn proposal_poll_check(pending: &PendingInputs, timed_out: bool) -> Result<(), String> {
    if !pending.forms.is_empty() || !pending.permissions.is_empty() {
        return Err("OpenCode requested human input or permission during ticket proposal generation.".into());
    }
    if timed_out {
        return Err("OpenCode did not finish generating a ticket proposal in time.".into());
    }
    Ok(())
}

fn generated_session_text(response: &Value) -> Result<String, String> {
    let text = response
        .get("text")
        .and_then(Value::as_str)
        .ok_or_else(|| "OpenCode returned an invalid session generation response.".to_owned())?;
    if text.trim().is_empty() {
        return Err(
            "OpenCode completed generation without returning any text. No ticket was created; try again or choose another model."
                .into(),
        );
    }
    Ok(text.to_owned())
}

// v2.1.4 assistant content embeds tool calls with stable IDs and state. Only
// forward identifiers and state, never their input, output, or error payloads.
fn observe_proposal_tools(messages: &Value, observed: &mut std::collections::HashMap<String, String>, progress: &mut impl FnMut(&str, &str, &str)) {
    let Some(messages) = messages.as_array() else { return };
    // History is requested newest-first. Introduce new calls oldest-first so
    // the UI's four-row window keeps the latest activity.
    for message in messages.iter().rev() {
        if message.get("type").and_then(Value::as_str) != Some("assistant") { continue; }
        let Some(parts) = message.get("content").and_then(Value::as_array) else { continue };
        for part in parts {
            if part.get("type").and_then(Value::as_str) != Some("tool") { continue; }
            let (Some(id), Some(name), Some(state)) = (part.get("id").and_then(Value::as_str), part.get("name").and_then(Value::as_str), part.pointer("/state/status").and_then(Value::as_str)) else { continue };
            if !safe_progress_identifier(id) || !safe_progress_identifier(name) { continue; }
            let status = match state { "streaming" | "running" => "started", "completed" => "completed", "error" => "failed", _ => continue };
            if let Some(previous) = observed.get(id) {
                if previous == status || previous != "started" { continue; }
            } else {
                if observed.len() >= 1024 { continue; }
                // Short calls may finish between polls. Still introduce the
                // call before its terminal update so the UI can display it.
                if status != "started" { progress(id, name, "started"); }
            }
            observed.insert(id.to_owned(), status.to_owned());
            progress(id, name, status);
        }
    }
}

pub fn safe_progress_identifier(value: &str) -> bool {
    !value.is_empty() && value.len() <= 128 && value.bytes().all(|c| c.is_ascii_alphanumeric() || b"_-.:".contains(&c))
}

fn ticket_research_permissions() -> Vec<PermissionRule> {
    [
        ("*", "*", "deny"),
        ("webfetch", "*", "allow"),
        ("websearch", "*", "allow"),
        ("skill", "ticket-management", "allow"),
        ("external_directory", "*", "allow"),
        ("read", "*ticket-management/references/capture.md", "allow"),
        ("read", "*ticket-management/references/ticket-format.md", "allow"),
        ("execute", "*", "deny"),
    ]
    .into_iter()
    .map(|(action, resource, effect)| PermissionRule {
        action: action.into(),
        resource: resource.into(),
        effect: effect.into(),
    })
    .collect()
}

#[cfg(test)]
fn completed_assistant_text(messages: &Value) -> Result<Option<String>, String> {
    completed_assistant_text_with_tools(messages, false)
}

fn completed_assistant_text_with_tools(
    messages: &Value,
    allow_tools: bool,
) -> Result<Option<String>, String> {
    let messages = messages
        .as_array()
        .ok_or_else(|| "OpenCode returned an invalid session message list.".to_owned())?;
    let Some(assistant) = messages
        .iter()
        .find(|message| message.get("type").and_then(Value::as_str) == Some("assistant"))
    else {
        return Ok(None);
    };
    let Some(finish) = assistant.get("finish").and_then(Value::as_str) else {
        return Ok(None);
    };
    if finish == "error" {
        return Err("OpenCode could not generate a ticket proposal.".into());
    }
    if finish == "tool-calls" {
        if allow_tools {
            return Ok(None);
        }
        return Err("OpenCode attempted to use a tool while preparing a ticket proposal.".into());
    }
    // OpenCode can continue after an output limit; do not treat that partial
    // assistant message as the final JSON proposal.
    if allow_tools && finish != "stop" {
        return Ok(None);
    }
    let parts = assistant
        .get("content")
        .and_then(Value::as_array)
        .ok_or_else(|| "OpenCode returned an invalid assistant message.".to_owned())?;
    let text = parts
        .iter()
        .filter(|part| part.get("type").and_then(Value::as_str) == Some("text"))
        .filter_map(|part| part.get("text").and_then(Value::as_str))
        .collect::<String>();
    Ok(Some(text))
}

impl Drop for Runtime {
    fn drop(&mut self) {
        self.shutdown();
    }
}

fn get_json<T: for<'de> Deserialize<'de>>(client: &Client, url: &str) -> Result<T, String> {
    get_value(client, url).and_then(|v| {
        serde_json::from_value(v).map_err(|e| format!("invalid OpenCode response: {e}"))
    })
}
fn get_value(client: &Client, url: &str) -> Result<Value, String> {
    checked(client.get(url).send().map_err(|e| e.to_string())?)?
        .json()
        .map_err(|e| format!("invalid OpenCode JSON: {e}"))
}
fn get_data_value(client: &Client, url: &str) -> Result<Value, String> {
    let value = get_value(client, url)?;
    value
        .get("data")
        .cloned()
        .ok_or_else(|| "invalid OpenCode response: missing data wrapper".to_owned())
}

fn session_exists_at(client: &Client, base_url: &str, id: &str) -> Result<bool, String> {
    let response = client
        .get(format!("{base_url}/api/session/{id}"))
        .send()
        .map_err(|error| error.to_string())?;
    if response.status().as_u16() == 404 {
        let _ = response.text();
        return Ok(false);
    }
    checked(response).map(|_| true)
}
fn get_data_with_cursor(
    client: &Client,
    url: &str,
    params: &[&str],
) -> Result<(Vec<Value>, Cursors), String> {
    get_data_with_cursor_inner(client, url, params, false)
}
fn get_data_with_cursor_required(client: &Client, url: &str, params: &[&str]) -> Result<(Vec<Value>, Cursors), String> {
    get_data_with_cursor_inner(client, url, params, true)
}
fn get_data_with_cursor_inner(client: &Client, url: &str, params: &[&str], require_cursor: bool) -> Result<(Vec<Value>, Cursors), String> {
    let query = params
        .chunks_exact(2)
        .map(|p| (p[0], p[1]))
        .collect::<Vec<_>>();
    let value = checked(
        client
            .get(url)
            .query(&query)
            .send()
            .map_err(|e| e.to_string())?,
    )?
    .json::<Value>()
    .map_err(|e| format!("invalid OpenCode JSON: {e}"))?;
    let data = value
        .get("data")
        .cloned()
        .ok_or_else(|| "invalid OpenCode response: missing data wrapper".to_owned())?;
    let cursor = match value.get("cursor") {
        Some(cursor) if cursor.is_object() => cursor.clone(),
        _ if require_cursor => return Err("invalid OpenCode response: missing pagination cursor".into()),
        _ => json!({}),
    };
    Ok((
        serde_json::from_value(data).map_err(|e| format!("invalid OpenCode response: {e}"))?,
        serde_json::from_value(cursor).map_err(|e| format!("invalid OpenCode cursor: {e}"))?,
    ))
}
fn parse_sse(response: Response) -> Result<Vec<Value>, String> {
    let body = response.text().map_err(|e| e.to_string())?;
    body.lines()
        .filter_map(|line| line.strip_prefix("data:"))
        .map(|line| {
            serde_json::from_str(line.trim())
                .map_err(|e| format!("invalid OpenCode event JSON: {e}"))
        })
        .collect()
}

fn parse_sse_with_cursor(response: Response) -> Result<(Vec<Value>, Option<String>), String> {
    let body = response.text().map_err(|e| e.to_string())?;
    let mut events = Vec::new();
    let mut cursor = None;
    for line in body.lines() {
        if let Some(id) = line.strip_prefix("id:") {
            cursor = Some(id.trim().to_owned());
        }
        if let Some(data) = line.strip_prefix("data:") {
            let value: Value = serde_json::from_str(data.trim())
                .map_err(|e| format!("invalid OpenCode event JSON: {e}"))?;
            if let Some(seq) = value
                .get("durable")
                .and_then(|item| item.get("seq"))
                .and_then(Value::as_u64)
            {
                cursor = Some(seq.to_string());
            }
            if let Some(value_cursor) = value
                .get("cursor")
                .and_then(Value::as_str)
                .or_else(|| value.get("seq").and_then(Value::as_str))
            {
                cursor = Some(value_cursor.to_owned());
            }
            events.push(value);
        }
    }
    Ok((events, cursor))
}
fn validate_session_id(id: &str) -> Result<String, String> {
    if id.is_empty() || id.chars().any(|c| matches!(c, '/' | '?' | '#' | '%')) {
        return Err("invalid OpenCode session ID".to_owned());
    }
    Ok(id.to_owned())
}
fn validate_request_id(id: &str) -> Result<String, String> {
    if id.is_empty() || id.chars().any(|c| matches!(c, '/' | '?' | '#' | '%')) {
        return Err("invalid OpenCode request ID".to_owned());
    }
    Ok(id.to_owned())
}
fn post_value<T: Serialize>(client: &Client, url: &str, body: &T) -> Result<Value, String> {
    checked(
        client
            .post(url)
            .json(body)
            .send()
            .map_err(|e| e.to_string())?,
    )?
    .json()
    .map_err(|e| format!("invalid OpenCode JSON: {e}"))
}
fn post_data_value<T: Serialize>(client: &Client, url: &str, body: &T) -> Result<Value, String> {
    let value = post_value(client, url, body)?;
    value
        .get("data")
        .cloned()
        .ok_or_else(|| "invalid OpenCode response: missing data wrapper".to_owned())
}
fn post_empty<T: Serialize>(client: &Client, url: &str, body: &T) -> Result<(), String> {
    checked(
        client
            .post(url)
            .json(body)
            .send()
            .map_err(|e| e.to_string())?,
    )
    .map(|_| ())
}
fn put_empty<T: Serialize>(client: &Client, url: &str, body: &T) -> Result<(), String> {
    checked(
        client
            .put(url)
            .json(body)
            .send()
            .map_err(|e| e.to_string())?,
    )
    .map(|_| ())
}
fn set_instruction_entry_at(
    client: &Client,
    base_url: &str,
    id: &str,
    key: &str,
    value: &str,
) -> Result<(), String> {
    put_empty(
        client,
        &format!("{base_url}/api/experimental/session/{id}/instructions/entries/{key}"),
        &json!({"value": value}),
    )
}
fn allow_directory_at(client: &Client, base_url: &str, id: &str, path: &str) -> Result<(), String> {
    allow_directory_actions_at(
        client,
        base_url,
        id,
        path,
        &["external_directory", "read", "edit"],
    )
}
fn allow_directory_actions_at(
    client: &Client,
    base_url: &str,
    id: &str,
    path: &str,
    actions: &[&str],
) -> Result<(), String> {
    let permissions = actions
        .iter()
        .into_iter()
        .flat_map(|action| {
            [path.to_owned(), format!("{path}/*")].into_iter().map(
                move |resource| json!({"action": action, "resource": resource, "effect": "allow"}),
            )
        })
        .collect::<Vec<_>>();
    checked(
        client
            .patch(format!("{base_url}/api/session/{id}"))
            .json(&json!({"permissions": permissions}))
            .send()
            .map_err(|e| e.to_string())?,
    )
    .map(|_| ())
}
fn delete_empty(client: &Client, url: &str) -> Result<(), String> {
    checked(client.delete(url).send().map_err(|e| e.to_string())?).map(|_| ())
}
fn checked(response: Response) -> Result<Response, String> {
    if response.status().is_success() {
        Ok(response)
    } else {
        let status = response.status();
        // Never return the server body: it is untrusted and may echo the
        // configured password (or contain other sensitive provider data).
        let _ = response.text();
        Err(format!("OpenCode API returned HTTP {status}"))
    }
}

pub fn is_not_found_api_error(error: &str) -> bool {
    error.starts_with("OpenCode API returned HTTP 404 ")
}
#[cfg(test)]
fn api_client(password: &str) -> Result<Client, String> {
    api_client_optional(Some(password))
}

fn api_client_optional(password: Option<&str>) -> Result<Client, String> {
    let mut headers = HeaderMap::new();
    if let Some(password) = password {
        let token = STANDARD.encode(format!("opencode:{password}"));
        headers.insert(
            AUTHORIZATION,
            HeaderValue::from_str(&format!("Basic {token}")).map_err(|e| e.to_string())?,
        );
    }
    Client::builder()
        .default_headers(headers)
        .timeout(Duration::from_secs(30))
        .build()
        .map_err(|e| e.to_string())
}

fn api_client_stream(password: &str) -> Result<Client, String> {
    let token = STANDARD.encode(format!("opencode:{password}"));
    let mut headers = HeaderMap::new();
    headers.insert(
        AUTHORIZATION,
        HeaderValue::from_str(&format!("Basic {token}")).map_err(|error| error.to_string())?,
    );
    Client::builder()
        .default_headers(headers)
        .connect_timeout(Duration::from_secs(10))
        .timeout(None)
        .build()
        .map_err(|error| error.to_string())
}

fn opencode_state_dir(executable: &Path) -> Result<PathBuf, String> {
    let output = Command::new(executable)
        .args(["debug", "paths", "state"])
        .output()
        .map_err(|error| format!("could not locate OpenCode service state: {error}"))?;
    if !output.status.success() {
        return Err("could not locate OpenCode service state (CLI debug paths failed)".into());
    }
    let path = String::from_utf8(output.stdout)
        .map_err(|_| "OpenCode returned an invalid service state path".to_owned())?;
    let path = PathBuf::from(path.trim());
    if !path.is_absolute() {
        return Err("OpenCode returned a non-absolute service state path".into());
    }
    Ok(path)
}

fn validate_shared_service_support(executable: &Path) -> Result<(), String> {
    let output = Command::new(executable)
        .args(["service", "--help"])
        .output()
        .map_err(|error| format!("could not inspect OpenCode shared-service support: {error}"))?;
    let help = String::from_utf8_lossy(&output.stdout).to_string()
        + &String::from_utf8_lossy(&output.stderr);
    if !output.status.success() || !help.contains("start") {
        return Err(
            "Incompatible OpenCode CLI: shared-service management with `service start` is required"
                .into(),
        );
    }
    Ok(())
}

fn read_service_registration(path: &Path) -> Result<Option<ServiceRegistration>, String> {
    let metadata = match std::fs::symlink_metadata(path) {
        Ok(metadata) => metadata,
        Err(error) if error.kind() == std::io::ErrorKind::NotFound => return Ok(None),
        Err(error) => {
            return Err(format!(
                "could not inspect OpenCode service registration: {error}"
            ))
        }
    };
    if !metadata.is_file() {
        return Err("OpenCode service registration is not a regular file".into());
    }
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        if metadata.permissions().mode() & 0o077 != 0 {
            return Err("OpenCode service registration permissions are too broad".into());
        }
    }
    let contents = std::fs::read(path)
        .map_err(|error| format!("could not read OpenCode service registration: {error}"))?;
    let registration: ServiceRegistration = serde_json::from_slice(&contents)
        .map_err(|_| "OpenCode service registration is invalid".to_owned())?;
    if registration.pid == 0 {
        return Err("OpenCode service registration has an invalid process ID".into());
    }
    Ok(Some(registration))
}

fn validate_local_service_url(raw: &str) -> Result<String, String> {
    let url = reqwest::Url::parse(raw)
        .map_err(|_| "OpenCode service registration has an invalid URL".to_owned())?;
    let local = url.host_str().is_some_and(|host| {
        host.eq_ignore_ascii_case("localhost")
            || host
                .parse::<std::net::IpAddr>()
                .is_ok_and(|address| address.is_loopback())
    });
    if url.scheme() != "http" || !local || url.username() != "" || url.password().is_some() {
        return Err("OpenCode service registration must point to a local HTTP service".into());
    }
    Ok(url.as_str().trim_end_matches('/').to_owned())
}

fn start_shared_service(executable: &Path) -> Result<(), String> {
    let output = Command::new(executable)
        .args(["service", "start"])
        .output()
        .map_err(|error| format!("could not start the OpenCode shared service: {error}"))?;
    if !output.status.success() {
        return Err("OpenCode could not start its shared service".into());
    }
    Ok(())
}

fn discover_or_start_service(
    executable: &Path,
    state_dir: &Path,
    timeout: Duration,
) -> Result<ServiceRegistration, String> {
    let registration_path = state_dir.join("service.json");
    if let Some(registration) = read_service_registration(&registration_path)? {
        return Ok(registration);
    }
    start_shared_service(executable)?;
    wait_for_registration(&registration_path, timeout)
}

fn wait_for_registration(path: &Path, timeout: Duration) -> Result<ServiceRegistration, String> {
    let deadline = Instant::now() + timeout;
    loop {
        if let Some(registration) = read_service_registration(path)? {
            return Ok(registration);
        }
        if Instant::now() >= deadline {
            return Err(
                "OpenCode shared service did not register before the startup timeout".into(),
            );
        }
        thread::sleep(Duration::from_millis(100));
    }
}

pub fn resolve_opencode() -> Result<PathBuf, String> {
    resolve_opencode_from(
        std::env::var_os("OPENCODE_BIN").as_deref(),
        std::env::var_os("PATH").as_deref(),
        home_dir().as_deref(),
    )
}
pub fn resolve_opencode_from(
    override_path: Option<&OsStr>,
    path: Option<&OsStr>,
    home: Option<&Path>,
) -> Result<PathBuf, String> {
    let mut candidates = Vec::new();
    let mut add = |p: PathBuf| {
        if !candidates.contains(&p) {
            candidates.push(p);
        }
    };
    if let Some(p) = override_path {
        add(PathBuf::from(p));
    }
    if let Some(p) = path {
        for dir in std::env::split_paths(p) {
            if !dir.as_os_str().is_empty() {
                add(dir.join("opencode"));
            }
        }
    }
    if let Some(h) = home {
        add(h.join(".opencode/bin/opencode"));
        add(h.join(".local/bin/opencode"));
    }
    let attempts = candidates
        .iter()
        .map(|p| p.display().to_string())
        .collect::<Vec<_>>()
        .join(", ");
    candidates.into_iter().find(|p| is_executable(p)).ok_or_else(|| format!("Could not find an executable OpenCode binary. Attempted: {attempts}. Set OPENCODE_BIN to the full path of the executable."))
}
fn home_dir() -> Option<PathBuf> {
    std::env::var_os("HOME")
        .map(PathBuf::from)
        .or_else(|| std::env::var_os("USERPROFILE").map(PathBuf::from))
}
fn is_executable(path: &Path) -> bool {
    path.is_file() && {
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            path.metadata()
                .map(|m| m.permissions().mode() & 0o111 != 0)
                .unwrap_or(false)
        }
        #[cfg(not(unix))]
        {
            true
        }
    }
}
pub fn validate_help(executable: &Path) -> Result<String, String> {
    // Validation must describe the binary itself, not shell startup files or
    // ambient environment inherited from another test/process.
    let output = Command::new(executable)
        .env_clear()
        .arg("--help")
        .output()
        .map_err(|e| format!("Incompatible OpenCode CLI: could not run help: {e}"))?;
    let text = String::from_utf8_lossy(&output.stdout).to_string()
        + &String::from_utf8_lossy(&output.stderr);
    if !text.contains("--server") || !text.contains("--session") {
        return Err(
            "Incompatible OpenCode CLI: root --help must advertise both --server and --session"
                .to_owned(),
        );
    }
    if !output.status.success() {
        return Err(format!(
            "Incompatible OpenCode CLI: --help exited with {output_status}",
            output_status = output.status
        ));
    }
    let version = Command::new(executable)
        .env_clear()
        .arg("--version")
        .output()
        .map_err(|e| e.to_string())?;
    if !version.status.success() {
        return Err(format!(
            "Could not determine OpenCode version: --version exited with {}",
            version.status
        ));
    }
    let version = String::from_utf8_lossy(&version.stdout).trim().to_owned();
    require_v2(&version)?;
    Ok(version)
}

const HEALTH_TIMEOUT: Duration = Duration::from_secs(16);

fn require_v2(version: &str) -> Result<(), String> {
    // `opencode --version` includes the command name and prefixes the
    // version with `v` (for example, `opencode v2.0.27`).  Keep accepting
    // the bare forms as well, since the API's version field and older CLI
    // builds may omit either of those decorations.
    let tokens: Vec<_> = version.split_whitespace().collect();
    let token = match tokens.as_slice() {
        [token] | ["opencode", token] => *token,
        _ => "",
    };
    let normalized = token.strip_prefix('v').unwrap_or(token);
    let components: Vec<_> = normalized.split('.').collect();
    let valid = components.len() == 3
        && components.iter().all(|component| {
            !component.is_empty() && component.chars().all(|c| c.is_ascii_digit())
        });
    let major = valid
        .then(|| components[0].parse::<u64>().ok())
        .flatten()
        .ok_or_else(|| format!("could not parse OpenCode version '{version}'"))?;
    if major != 2 {
        return Err(format!("unsupported OpenCode major version {major}; this app requires v2 (installed: {version})"));
    }
    Ok(())
}

#[cfg(test)]
#[path = "../test_support/resource_lock.rs"]
mod test_resource_lock;

#[cfg(test)]
mod tests {
    use super::test_resource_lock::ResourceLock;
    use super::*;
    use std::fs;
    use std::io::{BufRead, BufReader, Read, Write};
    use std::net::TcpListener;
    use std::thread;
    use tempfile::tempdir;

    #[test]
    fn shutdown_is_idempotent_and_rejects_new_commands() {
        let runtime = Runtime::new();
        assert!(!runtime.is_shutting_down());
        runtime.shutdown();
        runtime.shutdown();
        assert!(runtime.is_shutting_down());
        let error = runtime
            .ensure_started()
            .expect_err("shutdown must be a hard gate");
        assert!(error.contains("shutting down"));
        assert!(runtime.write_terminal("ses_1", "x").is_err());
    }

    #[test]
    fn service_registration_reads_private_password_without_serializing_it() {
        let directory = tempdir().unwrap();
        let path = directory.path().join("service.json");
        fs::write(
            &path,
            r#"{"url":"http://127.0.0.1:49374","version":"2.1.4","pid":123,"password":"private-test-secret"}"#,
        )
        .unwrap();
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            fs::set_permissions(&path, fs::Permissions::from_mode(0o600)).unwrap();
        }
        let registration = read_service_registration(&path).unwrap().unwrap();
        assert_eq!(registration.url, "http://127.0.0.1:49374");
        assert_eq!(
            registration.password.as_deref(),
            Some("private-test-secret")
        );
        assert!(validate_local_service_url(&registration.url).is_ok());
        assert!(validate_local_service_url("http://example.com:49374").is_err());
    }

    #[cfg(unix)]
    #[test]
    fn shared_service_requires_cli_lifecycle_support() {
        let directory = tempdir().unwrap();
        let executable = directory.path().join("opencode");
        fs::write(
            &executable,
            "#!/bin/sh\n[ \"$1 $2\" = \"service --help\" ] || exit 1\nprintf 'start status\\n'\n",
        )
        .unwrap();
        make_executable(&executable);
        assert!(validate_shared_service_support(&executable).is_ok());

        fs::write(&executable, "#!/bin/sh\nexit 1\n").unwrap();
        make_executable(&executable);
        assert!(validate_shared_service_support(&executable)
            .unwrap_err()
            .contains("service start"));
    }

    #[cfg(unix)]
    #[test]
    fn service_registration_rejects_broad_file_permissions() {
        use std::os::unix::fs::PermissionsExt;
        let directory = tempdir().unwrap();
        let path = directory.path().join("service.json");
        fs::write(
            &path,
            r#"{"url":"http://127.0.0.1:49374","pid":123,"password":"secret"}"#,
        )
        .unwrap();
        fs::set_permissions(&path, fs::Permissions::from_mode(0o644)).unwrap();
        assert!(matches!(
            read_service_registration(&path),
            Err(error) if error.contains("permissions are too broad")
        ));
    }

    #[cfg(unix)]
    #[test]
    fn shared_service_is_reused_without_running_start_command() {
        use std::os::unix::fs::PermissionsExt;
        let directory = tempdir().unwrap();
        let executable = directory.path().join("opencode");
        let state_dir = directory.path().join("state");
        fs::create_dir_all(&state_dir).unwrap();
        fs::write(
            state_dir.join("service.json"),
            r#"{"url":"http://127.0.0.1:49374","version":"2.1.4","pid":123,"password":"test-secret"}"#,
        )
        .unwrap();
        fs::set_permissions(
            state_dir.join("service.json"),
            fs::Permissions::from_mode(0o600),
        )
        .unwrap();
        fs::write(&executable, "#!/bin/sh\nexit 9\n").unwrap();
        make_executable(&executable);

        let registration = discover_or_start_service(&executable, &state_dir, Duration::ZERO)
            .expect("registered service should be reused");
        assert_eq!(registration.pid, 123);
    }

    #[cfg(unix)]
    #[test]
    fn unauthorized_registered_service_fails_without_starting_another_server() {
        use std::os::unix::fs::PermissionsExt;
        let directory = tempdir().unwrap();
        let executable = directory.path().join("opencode");
        let state_dir = directory.path().join("state");
        fs::create_dir_all(&state_dir).unwrap();
        let started_marker = directory.path().join("started");
        let script = format!("#!/bin/sh\ntouch '{}'\nexit 1\n", started_marker.display());
        fs::write(&executable, script).unwrap();
        make_executable(&executable);

        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let registration_path = state_dir.join("service.json");
        fs::write(
            &registration_path,
            format!(
                r#"{{"url":"http://{address}","version":"2.1.4","pid":123,"password":"wrong-secret"}}"#
            ),
        )
        .unwrap();
        fs::set_permissions(&registration_path, fs::Permissions::from_mode(0o600)).unwrap();
        let server = thread::spawn(move || {
            let (mut stream, _) = listener.accept().unwrap();
            let mut reader = BufReader::new(stream.try_clone().unwrap());
            let mut line = String::new();
            loop {
                line.clear();
                reader.read_line(&mut line).unwrap();
                if line == "\r\n" {
                    break;
                }
            }
            stream
                .write_all(
                    b"HTTP/1.1 401 Unauthorized\r\nContent-Length: 0\r\nConnection: close\r\n\r\n",
                )
                .unwrap();
        });

        let registration = discover_or_start_service(&executable, &state_dir, Duration::ZERO)
            .expect("registered server must be reused even when its API auth fails");
        let client = api_client_optional(registration.password.as_deref()).unwrap();
        let error =
            get_json::<Info>(&client, &format!("{}/api/info", registration.url)).unwrap_err();
        assert!(error.contains("HTTP 401"));
        assert!(!started_marker.exists());
        server.join().unwrap();
    }

    #[cfg(unix)]
    #[test]
    fn absent_shared_service_is_started_and_registration_is_loaded() {
        let directory = tempdir().unwrap();
        let executable = directory.path().join("opencode");
        let state_dir = directory.path().join("state");
        fs::create_dir_all(&state_dir).unwrap();
        let registration = state_dir.join("service.json");
        let script = format!(
            "#!/bin/sh\n[ \"$1 $2\" = \"service start\" ] || exit 9\nprintf '%s\\n' '{{\"url\":\"http://127.0.0.1:49374\",\"version\":\"2.1.4\",\"pid\":123,\"password\":\"test-secret\"}}' > '{}'\nchmod 600 '{}'\n",
            registration.display(),
            registration.display()
        );
        fs::write(&executable, script).unwrap();
        make_executable(&executable);

        let found = discover_or_start_service(&executable, &state_dir, Duration::from_secs(1))
            .expect("service start should publish registration");
        assert_eq!(found.pid, 123);
        assert_eq!(found.password.as_deref(), Some("test-secret"));
    }

    #[test]
    fn tauri_session_results_serialize_with_frontend_casing() {
        let history = SessionHistory {
            session_id: "ses_wire".into(),
            data: vec![json!({"type":"user"})],
            cursor: Cursors {
                previous: None,
                next: Some("cursor-2".into()),
            },
        };
        assert_eq!(
            serde_json::to_value(&history).unwrap(),
            json!({
                "sessionId":"ses_wire",
                "data":[{"type":"user"}],
                "cursor":{"previous":null,"next":"cursor-2"}
            })
        );

        let active: ActiveSession = serde_json::from_value(json!({"type":"running"})).unwrap();
        let status = SessionStatus {
            session_id: "ses_wire".into(),
            active: Some(active.clone()),
            outcome: None,
            application_status: SessionApplicationStatus::Running,
        };
        let status_wire = serde_json::to_value(&status).unwrap();
        assert_eq!(status_wire["sessionId"], "ses_wire");
        assert_eq!(status_wire["active"], json!({"kind":"running"}));
        assert_eq!(status_wire["applicationStatus"], "running");
        assert_eq!(
            serde_json::to_value(SessionApplicationStatus::Idle).unwrap(),
            json!("idle")
        );
        assert_eq!(
            serde_json::to_value(SessionApplicationStatus::Retrying).unwrap(),
            json!("retrying")
        );
        assert!(status_wire.get("session_id").is_none());

        let reconciliation = SessionReconciliation {
            session_id: "ses_wire".into(),
            cursor: Some("cursor-3".into()),
            history,
            active: Some(active),
            permissions: Vec::new(),
            forms: Vec::new(),
            durable_events: Vec::new(),
            status: SessionApplicationStatus::WaitingForInput,
        };
        let wire = serde_json::to_value(reconciliation).unwrap();
        assert_eq!(wire["durableEvents"], json!([]));
        assert_eq!(wire["status"], "waitingForInput");
        assert!(wire.get("durable_events").is_none());
    }

    #[test]
    fn classifier_never_calls_inactive_session_complete() {
        assert_eq!(
            classify_session_status(SessionEvidence::default()),
            SessionApplicationStatus::Unknown
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                outcome: Some("succeeded"),
                history: &[json!({"type":"user"})],
                ..Default::default()
            }),
            SessionApplicationStatus::ReadyForReview
        );
    }

    #[test]
    fn retry_assessment_requires_empty_or_explicit_user_history() {
        assert_eq!(
            assess_initial_prompt_retry(&[]),
            InitialPromptRetryAssessment::SafeToSend
        );
        assert_eq!(
            assess_initial_prompt_retry(&[json!({"type":"user"})]),
            InitialPromptRetryAssessment::AlreadyAccepted
        );
        assert_eq!(
            assess_initial_prompt_retry(&[json!({"type":"assistant"})]),
            InitialPromptRetryAssessment::Ambiguous
        );
        assert_eq!(
            assess_initial_prompt_retry(&[json!({"unexpected":"shape"})]),
            InitialPromptRetryAssessment::Ambiguous
        );
    }

    #[test]
    fn classifier_prioritizes_pending_input_and_failure() {
        let permission = [json!({"id":"p1"})];
        assert_eq!(
            classify_session_status(SessionEvidence {
                active: Some(&ActiveSession {
                    kind: "running".into()
                }),
                permissions: &permission,
                ..Default::default()
            }),
            SessionApplicationStatus::WaitingForInput
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                outcome: Some("failed"),
                ..Default::default()
            }),
            SessionApplicationStatus::Failed
        );
    }

    #[test]
    fn empty_durable_log_keeps_volatile_resume_evidence_separate_from_failure() {
        let active = ActiveSession { kind: "running".into() };
        let permission = [json!({"id":"p1"})];
        let form = [json!({"id":"f1"})];
        let busy = [json!({"type":"session.status","properties":{"status":{"type":"busy"}}})];
        let base = SessionEvidence {
            active: Some(&active),
            outcome: Some("failed"),
            durable_log_empty: Some(true),
            ..Default::default()
        };
        assert_eq!(classify_session_status(SessionEvidence { events: &busy, ..base.clone() }), SessionApplicationStatus::Running);
        assert_eq!(classify_session_status(SessionEvidence { permissions: &permission, ..base.clone() }), SessionApplicationStatus::WaitingForInput);
        assert_eq!(classify_session_status(SessionEvidence { forms: &form, ..base.clone() }), SessionApplicationStatus::WaitingForInput);

        let failed_callback = [json!({"type":"session.execution.failed"})];
        assert_eq!(classify_session_status(SessionEvidence {
            active: None,
            permissions: &permission,
            events: &failed_callback,
            ..base
        }), SessionApplicationStatus::Failed);
    }

    #[test]
    fn classifier_distinguishes_idle_completion_retry_and_unknown() {
        let history = [json!({"type":"assistant"})];
        assert_eq!(
            classify_session_status(SessionEvidence {
                events: &[json!({"type":"session.idle"})],
                ..Default::default()
            }),
            SessionApplicationStatus::Idle
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                active: Some(&ActiveSession {
                    kind: "running".into(),
                }),
                events: &[json!({"type":"session.idle"})],
                ..Default::default()
            }),
            SessionApplicationStatus::Running
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                events: &[
                    json!({"type":"session.status","properties":{"status":{"type":"retry"}}})
                ],
                ..Default::default()
            }),
            SessionApplicationStatus::Retrying
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                events: &[
                    json!({"type":"session.execution.succeeded"}),
                    json!({"type":"session.idle"}),
                ],
                history: &history,
                ..Default::default()
            }),
            SessionApplicationStatus::ReadyForReview
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                events: &[json!({"type":"session.execution.failed"})],
                ..Default::default()
            }),
            SessionApplicationStatus::Failed
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                active: Some(&ActiveSession {
                    kind: "running".into(),
                }),
                forms: &[json!({"id":"form-1"})],
                ..Default::default()
            }),
            SessionApplicationStatus::WaitingForInput
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                events: &[json!({"type":"session.updated","properties":{"title":"question"}})],
                ..Default::default()
            }),
            SessionApplicationStatus::Unknown
        );
        assert_eq!(
            classify_session_status(SessionEvidence::default()),
            SessionApplicationStatus::Unknown
        );
        let active_idle = json!({"type":"session.idle","properties":{"sessionID":"ses_current"}});
        assert_eq!(
            apply_current_session_event(
                SessionApplicationStatus::Running,
                Some(&active_idle),
                false,
                true,
            ),
            SessionApplicationStatus::Running,
            "an idle event must not replace stronger active-running evidence"
        );
        assert_eq!(
            apply_current_session_event(
                SessionApplicationStatus::Running,
                Some(&active_idle),
                false,
                false,
            ),
            SessionApplicationStatus::Idle,
            "an idle event still marks an inactive session idle"
        );
        assert_eq!(
            apply_current_session_event(
                SessionApplicationStatus::Running,
                Some(&active_idle),
                true,
                false,
            ),
            SessionApplicationStatus::Running,
            "pending human input still takes precedence over an idle signal"
        );
    }

    #[test]
    fn resumed_conversation_clears_prior_failure_without_clearing_other_session_failure() {
        let resumed_events = [
            json!({"type":"session.execution.failed"}),
            json!({"type":"session.execution.started"}),
        ];
        assert_eq!(
            classify_session_status(SessionEvidence {
                outcome: Some("failed"),
                events: &resumed_events,
                ..Default::default()
            }),
            SessionApplicationStatus::Running,
            "a newer execution in this conversation must supersede its prior failure"
        );
        for (last_event, expected) in [
            ("session.idle", SessionApplicationStatus::Idle),
            ("session.execution.succeeded", SessionApplicationStatus::ReadyForReview),
        ] {
            assert_eq!(
                classify_session_status(SessionEvidence {
                    outcome: Some("failed"),
                    events: &[
                        json!({"type":"session.execution.failed"}),
                        json!({"type":"session.execution.started"}),
                        json!({"type":last_event}),
                    ],
                    history: &[json!({"type":"assistant"})],
                    ..Default::default()
                }),
                expected,
                "a previous failure must stay cleared after {last_event}"
            );
        }

        assert_eq!(
            classify_session_status(SessionEvidence {
                outcome: Some("failed"),
                events: &[json!({"type":"session.execution.failed"})],
                ..Default::default()
            }),
            SessionApplicationStatus::Failed,
            "a separate conversation with no resumed execution must keep its failure"
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                outcome: Some("failed"),
                events: &[
                    json!({"type":"session.execution.started"}),
                    json!({"type":"session.execution.succeeded"}),
                ],
                history: &[json!({"type":"assistant"})],
                ..Default::default()
            }),
            SessionApplicationStatus::ReadyForReview,
            "the latest durable successful lifecycle supersedes a stale outcome even without an earlier logged failure"
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                outcome: Some("failed"),
                events: &[
                    json!({"type":"session.execution.started"}),
                    json!({"type":"session.execution.succeeded"}),
                    json!({"type":"session.execution.failed"}),
                ],
                ..Default::default()
            }),
            SessionApplicationStatus::Failed,
            "a later durable failure remains authoritative"
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                outcome: Some("failed"),
                events: &[json!({"type":"session.status","properties":{"status":{"type":"busy"}}})],
                ..Default::default()
            }),
            SessionApplicationStatus::Failed,
            "unsequenced activity alone must not supersede a failed outcome"
        );
        assert_eq!(
            classify_session_status(SessionEvidence {
                outcome: Some("failed"),
                active: Some(&ActiveSession {
                    kind: "busy".into(),
                }),
                events: &[
                    json!({"type":"session.execution.started"}),
                    json!({"type":"session.execution.failed"}),
                ],
                ..Default::default()
            }),
            SessionApplicationStatus::Failed,
            "a failure after resumption must remain visible"
        );
    }

    #[test]
    fn stale_sse_start_cannot_mask_later_durable_failure() {
        let mut events = vec![json!({"type":"session.execution.failed","durable":{"aggregateID":"ses_x","seq":8}})];
        let delayed_start = json!({"type":"session.execution.started","durable":{"aggregateID":"ses_x","seq":7}});
        order_and_deduplicate_durable_events(&mut events);
        assert!(!append_current_durable_event(&mut events, Some(&delayed_start)));
        assert_eq!(events.len(), 1);
        assert_eq!(classify_session_status(SessionEvidence { events: &events, ..Default::default() }), SessionApplicationStatus::Failed);
    }

    #[test]
    fn wrapped_durable_events_sequence_by_payload_and_unsequenced_activity_keeps_failure() {
        let failure = json!({"payload":{"type":"session.execution.failed","durable":{"aggregateID":"ses_x","seq":8}}});
        let stale_start = json!({"payload":{"type":"session.execution.started","durable":{"aggregateID":"ses_x","seq":7}}});
        assert_eq!(durable_sequence(&failure), Some(("ses_x", 8)));
        let mut events = vec![failure.clone()];
        assert!(!append_current_durable_event(&mut events, Some(&stale_start)));
        events.push(json!({"type":"session.status","properties":{"status":{"type":"busy"}}}));
        assert_eq!(classify_session_status(SessionEvidence { events: &events, ..Default::default() }), SessionApplicationStatus::Failed);

        let resumed = json!({"payload":{"type":"session.execution.started","durable":{"aggregateID":"ses_x","seq":9}}});
        let mut events = vec![failure, resumed];
        events.push(json!({"type":"session.status","properties":{"status":{"type":"busy"}}}));
        assert_eq!(classify_session_status(SessionEvidence { outcome: Some("failed"), events: &events, ..Default::default() }), SessionApplicationStatus::Running);
    }

    #[test]
    fn durable_ordering_preserves_unsequenced_and_other_aggregate_positions() {
        let legacy = json!({"type":"session.status","data":{"status":{"type":"busy"}}});
        let other_aggregate = json!({"type":"session.execution.started","durable":{"aggregateID":"other","seq":9}});
        let mut events = vec![
            json!({"type":"session.execution.started","durable":{"aggregateID":"ses_x","seq":2}}),
            legacy.clone(),
            other_aggregate.clone(),
            json!({"type":"session.execution.failed","durable":{"aggregateID":"ses_x","seq":1}}),
        ];
        order_and_deduplicate_durable_events(&mut events);
        assert_eq!(events, vec![
            json!({"type":"session.execution.failed","durable":{"aggregateID":"ses_x","seq":1}}),
            legacy,
            other_aggregate,
            json!({"type":"session.execution.started","durable":{"aggregateID":"ses_x","seq":2}}),
        ]);
    }

    #[test]
    fn rejected_stale_callback_does_not_apply_idle_status() {
        let mut events = vec![json!({"type":"session.execution.started","durable":{"aggregateID":"ses_x","seq":2}})];
        let delayed_idle = json!({"type":"session.idle","durable":{"aggregateID":"ses_x","seq":1}});
        let accepted = append_current_durable_event(&mut events, Some(&delayed_idle));
        let status = apply_current_session_event(
            SessionApplicationStatus::Running,
            accepted.then_some(&delayed_idle),
            false,
            false,
        );
        assert!(!accepted);
        assert_eq!(status, SessionApplicationStatus::Running);
    }

    #[test]
    fn active_snapshot_recovers_failed_outcome_when_event_log_is_empty() {
        let active = ActiveSession { kind: "running".into() };
        assert_eq!(classify_session_status(SessionEvidence {
            active: Some(&active), outcome: Some("failed"), ..Default::default()
        }), SessionApplicationStatus::Running);
        assert_eq!(classify_session_status(SessionEvidence {
            active: Some(&active), outcome: Some("failed"),
            events: &[json!({"type":"session.execution.failed"})], ..Default::default()
        }), SessionApplicationStatus::Failed,
            "a failure event must beat a concurrent active snapshot");
    }

    #[test]
    fn path_free_fallback_resolves_home() {
        let d = tempdir().unwrap();
        let p = d.path().join(".local/bin/opencode");
        fs::create_dir_all(p.parent().unwrap()).unwrap();
        fs::write(&p, "x").unwrap();
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            fs::set_permissions(&p, fs::Permissions::from_mode(0o755)).unwrap();
        }
        assert_eq!(
            resolve_opencode_from(None, None, Some(d.path())).unwrap(),
            p
        );
    }
    #[test]
    fn resolver_diagnostics_list_attempts() {
        let e = resolve_opencode_from(Some(OsStr::new("/missing")), None, None).unwrap_err();
        assert!(e.contains("/missing") && e.contains("OPENCODE_BIN"));
    }
    #[test]
    fn resolver_prefers_override_and_resolves_path_without_environment_mutation() {
        let d = tempdir().unwrap();
        let path_dir = d.path().join("path");
        let override_dir = d.path().join("override");
        fs::create_dir_all(&path_dir).unwrap();
        fs::create_dir_all(&override_dir).unwrap();
        let path_binary = path_dir.join("opencode");
        let override_binary = override_dir.join("opencode");
        for binary in [&path_binary, &override_binary] {
            fs::write(binary, "x").unwrap();
            make_executable(binary);
        }
        let path = std::env::join_paths([path_dir.as_path()]).unwrap();
        assert_eq!(
            resolve_opencode_from(None, Some(&path), None).unwrap(),
            path_binary
        );
        assert_eq!(
            resolve_opencode_from(Some(override_binary.as_os_str()), Some(&path), None).unwrap(),
            override_binary
        );
    }

    #[test]
    fn resolver_reports_non_executable_override_and_path_candidates() {
        let d = tempdir().unwrap();
        let override_binary = d.path().join("override");
        let path_dir = d.path().join("path");
        fs::create_dir_all(&path_dir).unwrap();
        fs::write(&override_binary, "not executable").unwrap();
        let path = std::env::join_paths([path_dir.as_path()]).unwrap();
        let error = resolve_opencode_from(Some(override_binary.as_os_str()), Some(&path), None)
            .unwrap_err();
        assert!(
            error.contains("OPENCODE_BIN")
                && error.contains("override")
                && error.contains("path/opencode")
        );
    }
    #[test]
    fn payload_is_exact_and_modelled() {
        let body = CreateSessionRequest {
            title: "t".into(),
            location: Location {
                directory: "/x".into(),
            },
            model: ModelReference {
                provider_id: "p".into(),
                id: "m".into(),
            },
            permissions: None,
        };
        assert_eq!(
            serde_json::to_value(body).unwrap(),
            json!({"title":"t","location":{"directory":"/x"},"model":{"providerID":"p","id":"m"}})
        );
    }

    #[test]
    fn model_catalog_accepts_only_enabled_current_models() {
        let catalog = parse_model_catalog(json!({"data":[
            {"providerID":"openai","id":"good","enabled":true,"status":"active"},
            {"providerID":"openai","id":"disabled","enabled":false,"status":"active"},
            {"providerID":"openai","id":"old","enabled":true,"status":"deprecated"},
            {"providerID":"opencode","id":"exo-free","enabled":true,"status":"active"}
        ]}))
        .unwrap();
        assert!(validate_model(
            &catalog,
            &ModelReference {
                provider_id: "openai".into(),
                id: "good".into()
            }
        )
        .is_ok());
        for id in ["disabled", "old"] {
            assert!(validate_model(
                &catalog,
                &ModelReference {
                    provider_id: "openai".into(),
                    id: id.into()
                }
            )
            .is_err());
        }
        assert!(validate_model(
            &catalog,
            &ModelReference {
                provider_id: "opencode".into(),
                id: "exo-free".into()
            }
        )
        .is_err());
        assert!(validate_model(
            &catalog,
            &ModelReference {
                provider_id: "missing".into(),
                id: "unknown".into()
            }
        )
        .is_err());
    }

    #[test]
    fn runtime_uses_wrapped_model_response_for_session_model_validation() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            for request_number in 0..7 {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut request_line = String::new();
                reader.read_line(&mut request_line).unwrap();
                let path = request_line.split_whitespace().nth(1).unwrap();
                let mut headers = String::new();
                loop {
                    let mut line = String::new();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" {
                        break;
                    }
                    headers.push_str(&line);
                }
                let length = headers
                    .lines()
                    .find_map(|line| {
                        line.to_ascii_lowercase()
                            .strip_prefix("content-length:")
                            .and_then(|value| value.trim().parse().ok())
                    })
                    .unwrap_or(0);
                let mut body = vec![0; length];
                reader.read_exact(&mut body).unwrap();

                if request_number == 0 {
                    assert_eq!(path, "/api/model");
                }
                let response_body = if path == "/api/model" {
                    r#"{"data":[{"providerID":"openai","id":"good","enabled":true,"status":"active"},{"providerID":"openai","id":"disabled","enabled":false,"status":"active"},{"providerID":"openai","id":"old","enabled":true,"status":"deprecated"},{"providerID":"opencode","id":"exo-free","enabled":true,"status":"active"}]}"#
                } else if path == "/api/session" {
                    assert_eq!(
                        String::from_utf8(body).unwrap(),
                        r#"{"title":"title","location":{"directory":"/tmp/project"},"model":{"providerID":"openai","id":"good"}}"#
                    );
                    r#"{"data":{"id":"ses_1"}}"#
                } else {
                    assert_eq!(path, "/api/session/ses_1/model");
                    assert_eq!(
                        String::from_utf8(body).unwrap(),
                        r#"{"model":{"id":"good","providerID":"openai"}}"#
                    );
                    ""
                };
                let status = if response_body.is_empty() {
                    "204 No Content"
                } else {
                    "200 OK"
                };
                let response = format!(
                    "HTTP/1.1 {status}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{response_body}",
                    response_body.len()
                );
                stream.write_all(response.as_bytes()).unwrap();
            }
        });

        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "test".into(),
                    version: "test".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        assert_eq!(runtime.models().unwrap()["data"][0]["id"], json!("good"));
        let good = ModelReference {
            provider_id: "openai".into(),
            id: "good".into(),
        };
        assert!(runtime
            .create_session("title", Path::new("/tmp/project"), good.clone())
            .is_ok());
        let invalid = ModelReference {
            provider_id: "openai".into(),
            id: "disabled".into(),
        };
        assert!(runtime
            .create_session("title", Path::new("/tmp/project"), invalid.clone())
            .is_err());
        assert!(runtime.set_session_model("ses_1", good).is_ok());
        assert!(runtime.set_session_model("ses_1", invalid).is_err());
        runtime.shutdown();
        server.join().unwrap();
    }

    #[test]
    fn session_directory_reads_open_codes_assigned_worktree_location() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            let (mut stream, _) = listener.accept().unwrap();
            let mut request = String::new();
            BufReader::new(stream.try_clone().unwrap())
                .read_line(&mut request)
                .unwrap();
            assert_eq!(
                request.split_whitespace().nth(1).unwrap(),
                "/api/session/ses_worktree"
            );
            let body = r#"{"data":{"id":"ses_worktree","location":{"directory":"/tmp/opencode-worktree"}}}"#;
            write!(
                stream,
                "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
                body.len(),
                body
            )
            .unwrap();
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "test".into(),
                    version: "test".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        assert_eq!(
            runtime.session_directory("ses_worktree").unwrap(),
            PathBuf::from("/tmp/opencode-worktree")
        );
        runtime.shutdown();
        server.join().unwrap();
    }

    #[test]
    fn help_rejects_incompatible_binary() {
        let _resource_guard = ResourceLock::acquire("opencode-cli-runtime");
        let d = tempdir().unwrap();
        let p = d.path().join("fake");
        fs::write(&p, "#!/bin/sh\necho bad").unwrap();
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            fs::set_permissions(&p, fs::Permissions::from_mode(0o755)).unwrap();
        }
        assert!(validate_help(&p).unwrap_err().contains("Incompatible"));
    }

    #[test]
    fn version_parsing_accepts_real_output_and_reasonable_variants() {
        for version in [
            "opencode v2.0.27",
            "v2.0.27",
            "2.0.27",
            "\n  opencode v2.0.27  \n",
        ] {
            assert!(require_v2(version).is_ok(), "expected {version:?} to parse");
        }
    }

    #[test]
    fn version_parsing_rejects_malformed_and_unsupported_versions() {
        for version in [
            "",
            "opencode",
            "opencode version",
            "opencode v2",
            "opencode vtwo.0.27",
        ] {
            assert!(
                require_v2(version)
                    .unwrap_err()
                    .contains("could not parse OpenCode version"),
                "expected {version:?} to be rejected as malformed"
            );
        }
        assert!(require_v2("opencode v3.0.0")
            .unwrap_err()
            .contains("unsupported OpenCode major version 3"));
    }

    #[test]
    fn help_accepts_real_v2027_output_and_rejects_unsupported_major() {
        let _resource_guard = ResourceLock::acquire("opencode-cli-runtime");
        let d = tempdir().unwrap();
        let p = d.path().join("fake");
        fs::write(&p, "#!/bin/sh\ncase \"$1\" in --help) echo '--server --session';; --version) echo 'opencode v2.0.27';; esac\n").unwrap();
        make_executable(&p);
        assert_eq!(validate_help(&p).unwrap(), "opencode v2.0.27");
        let major_three = d.path().join("major-three");
        fs::write(&major_three, "#!/bin/sh\ncase \"$1\" in --help) echo '--server --session';; --version) echo 'opencode v3.0.0';; esac\n").unwrap();
        make_executable(&major_three);
        assert!(validate_help(&major_three)
            .unwrap_err()
            .contains("unsupported OpenCode major version 3"));
    }

    #[test]
    fn api_routes_send_authenticated_exact_requests_and_unwrap_data() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            let expected = [
                ("GET", "/api/info", ""),
                ("GET", "/api/model", ""),
                (
                    "POST",
                    "/api/session",
                    r#"{"title":"title","location":{"directory":"/tmp/project"},"model":{"providerID":"openai","id":"gpt-6-luna"}}"#,
                ),
                (
                    "POST",
                    "/api/session/ses_1/model",
                    r#"{"model":{"id":"gpt-6-luna","providerID":"openai"}}"#,
                ),
                ("POST", "/api/session/ses_1/prompt", r#"{"text":"hello"}"#),
                (
                    "POST",
                    "/api/session/ses_1/permission/p1/reply",
                    r#"{"decision":"once","message":"approved for this turn"}"#,
                ),
                (
                    "POST",
                    "/api/session/ses_1/form/f1/reply",
                    r#"{"answer":{"name":"Ada"}}"#,
                ),
                ("DELETE", "/api/session/ses_1/form/f1", ""),
            ];
            for (method, path, body) in expected {
                let (stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut request_line = String::new();
                reader.read_line(&mut request_line).unwrap();
                let mut headers = String::new();
                loop {
                    let mut line = String::new();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" {
                        break;
                    }
                    headers.push_str(&line);
                }
                let length = headers
                    .lines()
                    .find_map(|line| {
                        line.to_ascii_lowercase()
                            .strip_prefix("content-length:")
                            .and_then(|n| n.trim().parse().ok())
                    })
                    .unwrap_or(0);
                let mut actual_body = vec![0; length];
                std::io::Read::read_exact(&mut reader, &mut actual_body).unwrap();
                assert_eq!(
                    request_line.split_whitespace().collect::<Vec<_>>(),
                    vec![method, path, "HTTP/1.1"]
                );
                assert!(headers.to_ascii_lowercase().contains(&format!(
                    "authorization: basic {}",
                    STANDARD.encode("opencode:secret").to_ascii_lowercase()
                )));
                assert_eq!(String::from_utf8(actual_body).unwrap(), body);
                let response_body = if path == "/api/info" {
                    r#"{"version":"2.0.27","pid":1}"#
                } else if path == "/api/model" {
                    r#"{"data":{"providers":[]}}"#
                } else if path == "/api/session" {
                    r#"{"data":{"id":"ses_1"}}"#
                } else {
                    ""
                };
                let status = if response_body.is_empty() {
                    "204 No Content"
                } else {
                    "200 OK"
                };
                let response = format!("HTTP/1.1 {status}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{response_body}", response_body.len());
                (&stream).write_all(response.as_bytes()).unwrap();
            }
        });
        let client = api_client("secret").unwrap();
        let base = format!("http://{address}");
        assert_eq!(
            get_json::<Info>(&client, &format!("{base}/api/info"))
                .unwrap()
                .version,
            "2.0.27"
        );
        assert_eq!(
            get_data_value(&client, &format!("{base}/api/model")).unwrap(),
            json!({"providers":[]})
        );
        let body = CreateSessionRequest {
            title: "title".into(),
            location: Location {
                directory: "/tmp/project".into(),
            },
            model: ModelReference {
                provider_id: "openai".into(),
                id: "gpt-6-luna".into(),
            },
            permissions: None,
        };
        assert_eq!(
            post_data_value(&client, &format!("{base}/api/session"), &body).unwrap(),
            json!({"id":"ses_1"})
        );
        post_empty(
            &client,
            &format!("{base}/api/session/ses_1/model"),
            &json!({"model":{"providerID":"openai","id":"gpt-6-luna"}}),
        )
        .unwrap();
        post_empty(
            &client,
            &format!("{base}/api/session/ses_1/prompt"),
            &PromptRequest {
                text: "hello".into(),
            },
        )
        .unwrap();
        post_empty(
            &client,
            &format!("{base}/api/session/ses_1/permission/p1/reply"),
            &PermissionReplyRequest {
                decision: "once".into(),
                message: Some("approved for this turn".into()),
            },
        )
        .unwrap();
        post_empty(
            &client,
            &format!("{base}/api/session/ses_1/form/f1/reply"),
            &FormReplyRequest {
                answer: json!({"name":"Ada"}),
            },
        )
        .unwrap();
        delete_empty(&client, &format!("{base}/api/session/ses_1/form/f1")).unwrap();
        server.join().unwrap();
    }

    #[test]
    fn ticket_session_instruction_and_directory_permissions_use_exact_routes_and_payloads() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            for (method, path, expected_body, status) in [
                (
                    "PUT",
                    "/api/experimental/session/ses_ticket-42/instructions/entries/workspace-ticket",
                    r#"{"value":"Keep this ticket context."}"#,
                    "204 No Content",
                ),
                (
                    "PATCH",
                    "/api/session/ses_ticket-42",
                    r#"{"permissions":[{"action":"external_directory","effect":"allow","resource":"/tmp/ticket"},{"action":"external_directory","effect":"allow","resource":"/tmp/ticket/*"},{"action":"read","effect":"allow","resource":"/tmp/ticket"},{"action":"read","effect":"allow","resource":"/tmp/ticket/*"},{"action":"edit","effect":"allow","resource":"/tmp/ticket"},{"action":"edit","effect":"allow","resource":"/tmp/ticket/*"}]}"#,
                    "403 Forbidden",
                ),
            ] {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut line = String::new();
                reader.read_line(&mut line).unwrap();
                assert_eq!(
                    line.split_whitespace().take(2).collect::<Vec<_>>(),
                    [method, path]
                );
                let mut headers = String::new();
                loop {
                    line.clear();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" {
                        break;
                    }
                    headers.push_str(&line);
                }
                let length = headers
                    .lines()
                    .find_map(|h| {
                        h.to_ascii_lowercase()
                            .strip_prefix("content-length:")
                            .and_then(|n| n.trim().parse().ok())
                    })
                    .unwrap_or(0);
                let mut body = vec![0; length];
                reader.read_exact(&mut body).unwrap();
                assert_eq!(String::from_utf8(body).unwrap(), expected_body);
                let response = format!("HTTP/1.1 {status}\r\nContent-Length: 20\r\nConnection: close\r\n\r\nsecret echoed body!");
                stream.write_all(response.as_bytes()).unwrap();
            }
        });
        let client = api_client("secret").unwrap();
        let base = format!("http://{address}");
        set_instruction_entry_at(
            &client,
            &base,
            "ses_ticket-42",
            "workspace-ticket",
            "Keep this ticket context.",
        )
        .unwrap();
        let error = allow_directory_at(&client, &base, "ses_ticket-42", "/tmp/ticket").unwrap_err();
        assert!(error.contains("HTTP 403"));
        assert!(!error.contains("secret echoed"));
        server.join().unwrap();
    }

    #[test]
    fn missing_session_detection_only_treats_http_404_as_absence() {
        for (status, expected) in [
            ("404 Not Found", Ok(false)),
            ("503 Unavailable", Err(())),
            ("200 OK", Ok(true)),
        ] {
            let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
            let address = listener.local_addr().unwrap();
            let status = status.to_owned();
            let server = thread::spawn(move || {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut line = String::new();
                reader.read_line(&mut line).unwrap();
                assert_eq!(
                    line.split_whitespace().take(2).collect::<Vec<_>>(),
                    ["GET", "/api/session/ses_missing"]
                );
                let mut line = String::new();
                loop {
                    line.clear();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" || line.is_empty() {
                        break;
                    }
                }
                let body = "{}";
                write!(
                    stream,
                    "HTTP/1.1 {status}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
                    body.len()
                )
                .unwrap();
            });
            let result = session_exists_at(
                &api_client("secret").unwrap(),
                &format!("http://{address}"),
                "ses_missing",
            );
            match expected {
                Ok(value) => assert_eq!(result.unwrap(), value),
                Err(()) => assert!(result.unwrap_err().contains("503")),
            }
            server.join().unwrap();
        }
    }

    #[test]
    fn proposal_generation_uses_the_transient_generate_contract() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            let (stream, _) = listener.accept().unwrap();
            let mut reader = BufReader::new(stream.try_clone().unwrap());
            let mut request_line = String::new();
            reader.read_line(&mut request_line).unwrap();
            let mut headers = String::new();
            let mut content_length = 0;
            loop {
                let mut line = String::new();
                reader.read_line(&mut line).unwrap();
                if line == "\r\n" {
                    break;
                }
                if let Some(length) = line.to_ascii_lowercase().strip_prefix("content-length:") {
                    content_length = length.trim().parse::<usize>().unwrap();
                }
                headers.push_str(&line);
            }
            let mut body = vec![0; content_length];
            std::io::Read::read_exact(&mut reader, &mut body).unwrap();
            assert_eq!(
                request_line.split_whitespace().collect::<Vec<_>>(),
                vec!["POST", "/api/session/ses_proposal/generate", "HTTP/1.1"]
            );
            assert!(headers.to_ascii_lowercase().contains(&format!(
                "authorization: basic {}",
                STANDARD.encode("opencode:secret").to_ascii_lowercase()
            )));
            assert_eq!(
                serde_json::from_slice::<Value>(&body).unwrap(),
                json!({"prompt":"Prepare a proposal"})
            );
            let response_body =
                r#"{"data":{"text":"{\"schemaVersion\":1,\"workType\":\"workspace\"}"}}"#;
            let response = format!(
                "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
                response_body.len(),
                response_body
            );
            (&stream).write_all(response.as_bytes()).unwrap();
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "fake".into(),
                    version: "2.0.27".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };
        let result = runtime
            .generate_session_text("ses_proposal", "Prepare a proposal")
            .unwrap();
        assert_eq!(result, r#"{"schemaVersion":1,"workType":"workspace"}"#);
        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn ticket_investigation_directory_access_is_read_only() {
        let directory = tempfile::tempdir().unwrap();
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let expected_directory = directory.path().canonicalize().unwrap();
        let server = thread::spawn(move || {
            let (mut stream, _) = listener.accept().unwrap();
            let mut reader = BufReader::new(stream.try_clone().unwrap());
            let mut request_line = String::new();
            reader.read_line(&mut request_line).unwrap();
            assert_eq!(
                request_line.split_whitespace().take(2).collect::<Vec<_>>(),
                ["PATCH", "/api/session/ses_investigation"]
            );
            let mut content_length = 0;
            loop {
                let mut line = String::new();
                reader.read_line(&mut line).unwrap();
                if line == "\r\n" {
                    break;
                }
                if let Some(length) = line.to_ascii_lowercase().strip_prefix("content-length:") {
                    content_length = length.trim().parse::<usize>().unwrap();
                }
            }
            let mut body = vec![0; content_length];
            reader.read_exact(&mut body).unwrap();
            let permissions: Value = serde_json::from_slice(&body).unwrap();
            let permissions = permissions["permissions"].as_array().unwrap();
            let actions = permissions
                .iter()
                .map(|permission| permission["action"].as_str().unwrap())
                .collect::<std::collections::HashSet<_>>();
            assert_eq!(
                actions,
                ["external_directory", "read"].into_iter().collect()
            );
            assert!(permissions.iter().any(|permission| {
                permission["resource"] == expected_directory.to_string_lossy().as_ref()
            }));
            stream
                .write_all(
                    b"HTTP/1.1 204 No Content\r\nContent-Length: 0\r\nConnection: close\r\n\r\n",
                )
                .unwrap();
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "fake".into(),
                    version: "2.1.4".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        runtime
            .allow_ticket_directory_read_only("ses_investigation", directory.path())
            .unwrap();
        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn generated_session_text_rejects_empty_output_with_actionable_error() {
        for response in [json!({"text": ""}), json!({"text": "  \n\t"})] {
            let error = generated_session_text(&response).unwrap_err();
            assert!(error.contains("completed generation without returning any text"));
            assert!(error.contains("try again or choose another model"));
            assert!(!error.contains("EOF"));
        }

        assert!(generated_session_text(&json!({"text": "proposal"})).is_ok());
        assert!(generated_session_text(&json!({}))
            .unwrap_err()
            .contains("invalid session generation response"));
    }

    #[test]
    fn ticket_proposal_permissions_deny_every_tool_and_prompt_extracts_finished_text() {
        let request = CreateSessionRequest {
            title: "proposal".into(),
            location: Location {
                directory: "/tmp/repository".into(),
            },
            model: ModelReference {
                provider_id: "fixture".into(),
                id: "model".into(),
            },
            permissions: Some(vec![PermissionRule {
                action: "*".into(),
                resource: "*".into(),
                effect: "deny".into(),
            }]),
        };
        let payload = serde_json::to_value(request).unwrap();
        assert_eq!(
            payload["permissions"],
            json!([{"action":"*","resource":"*","effect":"deny"}])
        );

        let messages = json!([
            {"type":"idle","outcome":"succeeded"},
            {"type":"assistant","finish":"stop","content":[
                {"type":"reasoning","text":"private reasoning"},
                {"type":"text","text":"{\"title\":\"Example\",\"body\":\"Idea\"}"}
            ]},
            {"type":"user","text":"synthetic prompt"}
        ]);
        assert_eq!(
            completed_assistant_text(&messages).unwrap().as_deref(),
            Some(r#"{"title":"Example","body":"Idea"}"#)
        );
        assert!(completed_assistant_text(&json!([
            {"type":"assistant","finish":"error","content":[]}
        ]))
        .unwrap_err()
        .contains("could not generate"));
        assert!(completed_assistant_text(&json!([
            {"type":"assistant","finish":"tool-calls","content":[]}
        ]))
        .unwrap_err()
        .contains("attempted to use a tool"));
    }

    #[test]
    fn proposal_poll_stops_for_pending_forms_permissions_or_timeout() {
        let empty = PendingInputs { session_id: "ses_fake".into(), forms: vec![], permissions: vec![] };
        assert!(proposal_poll_check(&empty, false).is_ok());
        assert!(proposal_poll_check(&empty, true).unwrap_err().contains("in time"));
        for pending in [PendingInputs { session_id: "ses_fake".into(), forms: vec![json!({"secret":"input"})], permissions: vec![] }, PendingInputs { session_id: "ses_fake".into(), forms: vec![], permissions: vec![json!({"secret":"permission"})] }] {
            let error = proposal_poll_check(&pending, false).unwrap_err();
            assert!(error.contains("human input or permission"));
            assert!(!error.contains("secret"));
        }
    }

    #[test]
    fn proposal_progress_tracks_parallel_v214_calls_without_sensitive_content() {
        let mut observed = std::collections::HashMap::new();
        let mut events = Vec::new();
        let calls: Vec<Value> = (0..7).map(|i| json!({"type":"tool", "id":format!("call_{i}"), "name":"websearch", "state":{"status":"running", "input":{"url":"secret"}}})).collect();
        let running = json!([{"type":"assistant","content":calls}]);
        observe_proposal_tools(&running, &mut observed, &mut |id, name, status| events.push((id.to_owned(), name.to_owned(), status.to_owned())));
        observe_proposal_tools(&running, &mut observed, &mut |id, name, status| events.push((id.to_owned(), name.to_owned(), status.to_owned())));
        let finished = json!([{"type":"assistant","content":[
            {"type":"tool","id":"call_5","name":"websearch","state":{"status":"error","error":"secret"}},
            {"type":"tool","id":"call_1","name":"websearch","state":{"status":"completed","content":"secret"}}
        ]}]);
        observe_proposal_tools(&finished, &mut observed, &mut |id, name, status| events.push((id.to_owned(), name.to_owned(), status.to_owned())));
        assert_eq!(events.len(), 9);
        assert_eq!(events[7], ("call_5".into(), "websearch".into(), "failed".into()));
        assert_eq!(events[8], ("call_1".into(), "websearch".into(), "completed".into()));
        assert!(!format!("{events:?}").contains("secret"));
        let mut unseen = std::collections::HashMap::new();
        let mut fast = Vec::new();
        observe_proposal_tools(&finished, &mut unseen, &mut |id, name, status| fast.push((id.to_owned(), name.to_owned(), status.to_owned())));
        assert_eq!(fast[0], ("call_5".into(), "websearch".into(), "started".into()));
        assert_eq!(fast[1], ("call_5".into(), "websearch".into(), "failed".into()));
    }

    #[test]
    fn proposal_progress_emits_new_calls_oldest_first_from_descending_history() {
        let messages = json!([
            {"type":"assistant","content":[{"type":"tool","id":"new","name":"webfetch","state":{"status":"running"}}]},
            {"type":"assistant","content":[{"type":"tool","id":"old","name":"websearch","state":{"status":"running"}}]}
        ]);
        let mut observed = std::collections::HashMap::new();
        let mut calls = Vec::new();
        observe_proposal_tools(&messages, &mut observed, &mut |id, _, _| calls.push(id.to_owned()));
        assert_eq!(calls, vec!["old", "new"]);
    }

    #[test]
    fn proposal_research_waits_through_tool_turns_for_final_text() {
        let rules = serde_json::to_value(ticket_research_permissions()).unwrap();
        assert_eq!(rules, json!([
            {"action":"*","resource":"*","effect":"deny"},
            {"action":"webfetch","resource":"*","effect":"allow"},
            {"action":"websearch","resource":"*","effect":"allow"},
            {"action":"skill","resource":"ticket-management","effect":"allow"},
            {"action":"external_directory","resource":"*","effect":"allow"},
            {"action":"read","resource":"*ticket-management/references/capture.md","effect":"allow"},
            {"action":"read","resource":"*ticket-management/references/ticket-format.md","effect":"allow"},
            {"action":"execute","resource":"*","effect":"deny"}
        ]));
        let intermediate = json!([
            {"type":"assistant","finish":"tool-calls","content":[{"type":"text","text":"Searching"}]}
        ]);
        assert_eq!(completed_assistant_text_with_tools(&intermediate, true).unwrap(), None);
        assert_eq!(completed_assistant_text_with_tools(&json!([
            {"type":"assistant","finish":"length","content":[{"type":"text","text":"partial"}]}
        ]), true).unwrap(), None);
        let finished = json!([
            {"type":"assistant","finish":"stop","content":[{"type":"text","text":"{\"status\":\"success\"}"}]},
            {"type":"assistant","finish":"tool-calls","content":[]}
        ]);
        assert_eq!(completed_assistant_text_with_tools(&finished, true).unwrap().as_deref(), Some("{\"status\":\"success\"}"));
        assert!(completed_assistant_text_with_tools(&json!([
            {"type":"assistant","finish":"error","content":[]}
        ]), true).is_err());
    }

    #[test]
    fn proposal_collector_uses_newest_assistant_in_descending_history() {
        let history = json!([
            {"type":"assistant","finish":"stop","content":[{"type":"text","text":"{\"status\":\"success\"}"}]},
            {"type":"assistant","finish":"tool-calls","content":[]},
            {"type":"user","content":[]}
        ]);
        assert_eq!(
            completed_assistant_text_with_tools(&history, true).unwrap().as_deref(),
            Some("{\"status\":\"success\"}")
        );
    }

    #[test]
    fn prompt_session_text_sends_prompt_collects_completion_and_deletes_session() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            for (expected_method, expected_path, response_body) in [
                (
                    "POST",
                    "/api/session/ses_proposal/prompt",
                    r#"{"data":{"id":"msg_user"}}"#,
                ),
                (
                    "GET",
                    "/api/session/ses_proposal/message?order=desc&limit=20",
                    r#"{"data":[{"type":"assistant","finish":"stop","content":[{"type":"text","text":"{\"title\":\"Example\",\"body\":\"Idea\"}"}]},{"id":"msg_user","type":"user"}]}"#,
                ),
                ("DELETE", "/api/session/ses_proposal", ""),
            ] {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut request_line = String::new();
                reader.read_line(&mut request_line).unwrap();
                let mut content_length = 0;
                loop {
                    let mut line = String::new();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" {
                        break;
                    }
                    if let Some(length) = line.to_ascii_lowercase().strip_prefix("content-length:")
                    {
                        content_length = length.trim().parse::<usize>().unwrap();
                    }
                }
                let mut body = vec![0; content_length];
                reader.read_exact(&mut body).unwrap();
                let request = request_line.split_whitespace().collect::<Vec<_>>();
                assert_eq!(request[0], expected_method);
                assert_eq!(request[1], expected_path);
                if expected_method == "POST" {
                    assert_eq!(
                        serde_json::from_slice::<Value>(&body).unwrap(),
                        json!({"text":"Prepare a proposal"})
                    );
                }
                let status = if expected_method == "DELETE" {
                    "204 No Content"
                } else {
                    "200 OK"
                };
                let response = format!(
                    "HTTP/1.1 {status}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
                    response_body.len(),
                    response_body
                );
                stream.write_all(response.as_bytes()).unwrap();
            }
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "fake".into(),
                    version: "2.1.4".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        let text = runtime
            .prompt_session_text("ses_proposal", "Prepare a proposal")
            .unwrap();
        assert_eq!(text, r#"{"title":"Example","body":"Idea"}"#);
        runtime.delete_session("ses_proposal").unwrap();
        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn prompt_session_text_waits_for_new_reply_on_reused_session() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            let mut posts = 0;
            let mut second_prompt_polls = 0;
            loop {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut request_line = String::new();
                reader.read_line(&mut request_line).unwrap();
                let mut content_length = 0;
                loop {
                    let mut line = String::new();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" {
                        break;
                    }
                    if let Some(length) = line.to_ascii_lowercase().strip_prefix("content-length:") {
                        content_length = length.trim().parse::<usize>().unwrap();
                    }
                }
                let mut body = vec![0; content_length];
                reader.read_exact(&mut body).unwrap();
                let request = request_line.split_whitespace().collect::<Vec<_>>();
                let response_body = match (request[0], request[1]) {
                    ("POST", "/api/session/ses_reused/prompt") => {
                        posts += 1;
                        let prompt = match posts { 1 => "First prompt", 2 => "Second prompt", _ => panic!("unexpected prompt") };
                        assert_eq!(serde_json::from_slice::<Value>(&body).unwrap(), json!({"text": prompt}));
                        if posts == 1 { r#"{"data":{"id":"user_1"}}"# } else { r#"{"data":{"id":"user_2"}}"# }
                    }
                    ("GET", "/api/session/ses_reused/message?order=desc&limit=20") => {
                        if posts == 0 {
                            r#"{"data":[]}"#
                        } else if posts == 1 {
                            r#"{"data":[{"id":"assistant_1","type":"assistant","finish":"stop","content":[{"type":"text","text":"First reply"}]},{"id":"user_1","type":"user"}]}"#
                        } else {
                            second_prompt_polls += 1;
                            if second_prompt_polls == 1 {
                                r#"{"data":[{"id":"user_2","type":"user","content":[]},{"id":"assistant_1","type":"assistant","finish":"stop","content":[{"type":"text","text":"First reply"}]}]}"#
                            } else {
                                r#"{"data":[{"id":"assistant_2","type":"assistant","finish":"stop","content":[{"type":"text","text":"Second reply"}]},{"id":"user_2","type":"user","content":[]},{"id":"assistant_1","type":"assistant","finish":"stop","content":[{"type":"text","text":"First reply"}]}]}"#
                            }
                        }
                    }
                    _ => panic!("unexpected request: {request_line}"),
                };
                write!(stream, "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}", response_body.len(), response_body).unwrap();
                if second_prompt_polls >= 2 {
                    break;
                }
            }
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo { executable: "fake".into(), version: "2.1.4".into(), base_url: format!("http://{address}") },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        assert_eq!(runtime.prompt_session_text("ses_reused", "First prompt").unwrap(), "First reply");
        assert_eq!(runtime.prompt_session_text("ses_reused", "Second prompt").unwrap(), "Second reply");
        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn submit_session_prompt_posts_without_waiting_for_session_history() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            let (mut stream, _) = listener.accept().unwrap();
            let mut reader = BufReader::new(stream.try_clone().unwrap());
            let mut request_line = String::new();
            reader.read_line(&mut request_line).unwrap();
            let mut content_length = 0;
            loop {
                let mut line = String::new();
                reader.read_line(&mut line).unwrap();
                if line == "\r\n" {
                    break;
                }
                if let Some(length) = line.to_ascii_lowercase().strip_prefix("content-length:") {
                    content_length = length.trim().parse::<usize>().unwrap();
                }
            }
            let mut body = vec![0; content_length];
            reader.read_exact(&mut body).unwrap();
            assert_eq!(
                request_line.split_whitespace().collect::<Vec<_>>(),
                ["POST", "/api/session/ses_investigation/prompt", "HTTP/1.1",]
            );
            assert_eq!(
                serde_json::from_slice::<Value>(&body).unwrap(),
                json!({"text":"Investigate requirements only"})
            );
            stream
                .write_all(b"HTTP/1.1 200 OK\r\nContent-Length: 11\r\nConnection: close\r\n\r\n{\"data\":{}}")
                .unwrap();
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "fake".into(),
                    version: "2.1.4".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        runtime
            .submit_session_prompt("ses_investigation", "Investigate requirements only")
            .unwrap();
        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn non_success_responses_include_status_without_credentials() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            // Keep this fixture entirely local to the test.  Reading the
            // request before replying also removes timing dependence when
            // this test runs beside the other socket fixtures.
            let (mut stream, _) = listener.accept().unwrap();
            let mut reader = BufReader::new(stream.try_clone().unwrap());
            let mut line = String::new();
            reader.read_line(&mut line).unwrap();
            assert!(line.starts_with("GET /api/info HTTP/1.1"));
            loop {
                line.clear();
                reader.read_line(&mut line).unwrap();
                if line == "\r\n" {
                    break;
                }
            }
            stream.write_all(b"HTTP/1.1 401 Unauthorized\r\nContent-Length: 7\r\nConnection: close\r\n\r\nprivate").unwrap();
        });
        let error = get_value(
            &api_client("secret").unwrap(),
            &format!("http://{address}/api/info"),
        )
        .unwrap_err();
        assert!(error.contains("HTTP 401"));
        assert!(!error.contains("secret"));
        server.join().unwrap();
    }

    #[test]
    fn server_error_body_cannot_echo_configured_password() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let secret = "configured-password";
        let server = thread::spawn(move || {
            let (mut stream, _) = listener.accept().unwrap();
            let body = format!("HTTP/1.1 500 Internal Server Error\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}", secret.len(), secret);
            stream.write_all(body.as_bytes()).unwrap();
        });
        let error = get_value(
            &api_client(secret).unwrap(),
            &format!("http://{address}/api/info"),
        )
        .unwrap_err();
        assert!(!error.contains(secret));
        server.join().unwrap();
    }

    #[test]
    fn session_reconciliation_prioritizes_pending_requests_over_active_run() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            for expected_path in [
                "/api/session/ses_exact/message?order=asc&limit=1",
                "/api/session/ses_exact",
                "/api/session/ses_exact/permission",
                "/api/session/ses_exact/form",
                "/api/experimental/session/ses_exact/log?follow=false",
            ] {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut request_line = String::new();
                reader.read_line(&mut request_line).unwrap();
                assert_eq!(
                    request_line.split_whitespace().collect::<Vec<_>>(),
                    vec!["GET", expected_path, "HTTP/1.1"]
                );
                loop {
                    let mut line = String::new();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" {
                        break;
                    }
                }
                let body = if expected_path.ends_with("/log?follow=false") {
                    "data: {\"seq\":18}\n\n"
                } else if expected_path.ends_with("/message?order=asc&limit=1") {
                    r#"{"data":[{"id":"m1"}],"cursor":{"next":"2"}}"#
                } else if expected_path == "/api/session/ses_exact" {
                    r#"{"data":{"outcome":null}}"#
                } else if expected_path.ends_with("/permission") {
                    r#"{"data":[{"id":"p1"}]}"#
                } else if expected_path.ends_with("/form") {
                    r#"{"data":[{"id":"f1"}]}"#
                } else {
                    r#"{"data":[]}"#
                };
                let response = format!(
                    "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
                    body.len(),
                    body
                );
                stream.write_all(response.as_bytes()).unwrap();
            }
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "fake".into(),
                    version: "2.1.4".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        let result = runtime
            .reconcile_session_with_active_and_event(
                "ses_exact",
                None,
                Some(ActiveSession {
                    kind: "running".into(),
                }),
                Some(&json!({"type":"session.idle","properties":{"sessionID":"ses_exact"}})),
            )
            .unwrap();
        assert_eq!(result.history.data, [json!({"id":"m1"})]);
        assert_eq!(result.status, SessionApplicationStatus::WaitingForInput);
        assert_eq!(result.permissions, [json!({"id":"p1"})]);
        assert_eq!(result.forms, [json!({"id":"f1"})]);
        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn active_session_snapshot_reopens_idle_ticket_when_start_event_was_missed() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let mut responses = Vec::new();
        for (active, history, outcome, events) in [
            (
                r#"{"data":{}}"#,
                r#"{"data":[]}"#,
                r#"{"data":{"outcome":null}}"#,
                "data: {\"id\":\"evt_1\",\"created\":1735689600000,\"type\":\"session.idle\",\"durable\":{\"aggregateID\":\"ses_exact\",\"seq\":1,\"version\":1},\"data\":{\"sessionID\":\"ses_exact\"}}\n\n",
            ),
            (
                r#"{"data":{"ses_exact":{"type":"running"}}}"#,
                r#"{"data":[{"id":"prior-message"}]}"#,
                r#"{"data":{"outcome":"succeeded"}}"#,
                "data: {\"id\":\"evt_2\",\"created\":1735689600000,\"type\":\"session.execution.succeeded\",\"durable\":{\"aggregateID\":\"ses_exact\",\"seq\":2,\"version\":1},\"data\":{\"sessionID\":\"ses_exact\"}}\n\ndata: {\"id\":\"evt_3\",\"created\":1735689601000,\"type\":\"session.idle\",\"durable\":{\"aggregateID\":\"ses_exact\",\"seq\":3,\"version\":1},\"data\":{\"sessionID\":\"ses_exact\"}}\n\n",
            ),
        ] {
            responses.extend([
                ("/api/session/active", active),
                (
                    "/api/session/ses_exact/message?order=asc&limit=1",
                    history,
                ),
                ("/api/session/ses_exact", outcome),
                ("/api/session/ses_exact/permission", r#"{"data":[]}"#),
                ("/api/session/ses_exact/form", r#"{"data":[]}"#),
                (
                    "/api/experimental/session/ses_exact/log?follow=false",
                    events,
                ),
            ]);
        }
        let server = thread::spawn(move || {
            for (expected_path, body) in responses {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut request_line = String::new();
                reader.read_line(&mut request_line).unwrap();
                assert_eq!(
                    request_line.split_whitespace().collect::<Vec<_>>(),
                    vec!["GET", expected_path, "HTTP/1.1"]
                );
                loop {
                    let mut line = String::new();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" {
                        break;
                    }
                }
                let response = format!(
                    "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
                    body.len(),
                    body
                );
                stream.write_all(response.as_bytes()).unwrap();
            }
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "fake".into(),
                    version: "2.1.4".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        assert_eq!(
            runtime.reconcile_session("ses_exact", None).unwrap().status,
            SessionApplicationStatus::Idle
        );
        assert_eq!(
            runtime.reconcile_session("ses_exact", None).unwrap().status,
            SessionApplicationStatus::Running,
            "a fresh active-session snapshot must recover a missed execution-start event"
        );

        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn durable_failure_resume_snapshot_and_later_failure_reconcile_in_order() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let lifecycle_event = |seq: u64, kind: &str| {
            format!(
                "data: {{\"id\":\"evt_{seq}\",\"created\":1735689600000,\"type\":\"{kind}\",\"durable\":{{\"aggregateID\":\"ses_ordered\",\"seq\":{seq},\"version\":1}},\"data\":{{\"sessionID\":\"ses_ordered\"}}}}\n\n"
            )
        };
        let mut responses = Vec::new();
        for (active, outcome, events) in [
            (r#"{"data":{}}"#, "failed", lifecycle_event(1, "session.execution.failed")),
            (r#"{"data":{"ses_ordered":{"type":"running"}}}"#, "failed", format!("{}{}", lifecycle_event(1, "session.execution.failed"), lifecycle_event(2, "session.execution.started"))),
            (r#"{"data":{"ses_ordered":{"type":"running"}}}"#, "failed", format!("{}{}", lifecycle_event(1, "session.execution.failed"), lifecycle_event(2, "session.execution.started"))),
            (r#"{"data":{"ses_ordered":{"type":"running"}}}"#, "failed", format!("{}{}{}", lifecycle_event(1, "session.execution.failed"), lifecycle_event(2, "session.execution.started"), lifecycle_event(3, "session.execution.failed"))),
            // OpenCode's default non-persistent event bus can return an empty
            // log even though the outcome snapshot still reflects an old turn.
            (r#"{"data":{"ses_ordered":{"type":"running"}}}"#, "failed", String::new()),
        ] {
            responses.extend([
                ("/api/session/active".to_owned(), active.to_owned()),
                ("/api/session/ses_ordered/message?order=asc&limit=1".to_owned(), r#"{"data":[{"id":"message-1"}]}"#.to_owned()),
                ("/api/session/ses_ordered".to_owned(), format!(r#"{{"data":{{"outcome":"{outcome}"}}}}"#)),
                ("/api/session/ses_ordered/permission".to_owned(), r#"{"data":[]}"#.to_owned()),
                ("/api/session/ses_ordered/form".to_owned(), r#"{"data":[]}"#.to_owned()),
                ("/api/experimental/session/ses_ordered/log?follow=false".to_owned(), events),
            ]);
            if active.contains("ses_ordered") && outcome == "failed" && responses.last().is_some_and(|(_, body)| body.is_empty()) {
                responses.push(("/api/session/active".to_owned(), r#"{"data":{}}"#.to_owned()));
            }
        }
        let server = thread::spawn(move || {
            for (expected_path, body) in responses {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut request_line = String::new();
                reader.read_line(&mut request_line).unwrap();
                assert_eq!(request_line.split_whitespace().nth(1), Some(expected_path.as_str()));
                loop {
                    let mut line = String::new();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" { break; }
                }
                write!(stream, "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}", body.len(), body).unwrap();
            }
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo { executable: "fake".into(), version: "2.1.4".into(), base_url: format!("http://{address}") },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };

        let failed = runtime.reconcile_session("ses_ordered", None).unwrap();
        assert_eq!(failed.status, SessionApplicationStatus::Failed);
        assert_eq!(failed.cursor.as_deref(), Some("1"), "durable seq is the numeric reconnect cursor");
        let resumed = runtime.reconcile_session("ses_ordered", None).unwrap();
        assert_eq!(resumed.status, SessionApplicationStatus::Running);
        assert_eq!(resumed.cursor.as_deref(), Some("2"));
        let snapshot_fallback = runtime.reconcile_session("ses_ordered", None).unwrap();
        assert_eq!(snapshot_fallback.status, SessionApplicationStatus::Running,
            "active snapshot must recover a resumed run when no lifecycle event is returned");
        assert_eq!(snapshot_fallback.cursor.as_deref(), Some("2"));
        let failed_again = runtime.reconcile_session("ses_ordered", None).unwrap();
        assert_eq!(failed_again.status, SessionApplicationStatus::Failed,
            "a later durable failure must supersede the resumed run");
        assert_eq!(failed_again.cursor.as_deref(), Some("3"));
        let recovered_from_snapshot = runtime.reconcile_session("ses_ordered", None).unwrap();
        assert_eq!(recovered_from_snapshot.status, SessionApplicationStatus::Failed,
            "a session that disappears on the post-log refresh must retain its failed outcome");
        assert_eq!(recovered_from_snapshot.cursor, None);

        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn session_history_pages_use_cursor_without_order_and_require_envelope() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            for (path, body) in [
                ("/api/session/ses_exact/message?order=desc&limit=100", r#"{"data":[],"cursor":{"next":"a+/="}}"#),
                ("/api/session/ses_exact/message?cursor=a%2B%2F%3D&limit=100", r#"{"data":[],"cursor":{}}"#),
                ("/api/session/ses_exact/message?order=desc&limit=100", r#"{"data":[]}"#),
            ] {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut line = String::new();
                reader.read_line(&mut line).unwrap();
                assert_eq!(line.split_whitespace().nth(1), Some(path));
                loop { line.clear(); reader.read_line(&mut line).unwrap(); if line == "\r\n" { break; } }
                write!(stream, "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}", body.len(), body).unwrap();
            }
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server { info: RuntimeInfo { executable: "fake".into(), version: "2.1.4".into(), base_url: format!("http://{address}") }, _password: "secret".into(), client: api_client("secret").unwrap() })),
            terminals: TerminalManager::default(), lifecycle: AtomicU8::new(0), lifecycle_gate: Mutex::new(()),
        };
        let first = runtime.session_history_page("ses_exact", None, 100).unwrap();
        assert_eq!(first.cursor.next.as_deref(), Some("a+/="));
        assert!(runtime.session_history_page("ses_exact", first.cursor.next.as_deref(), 100).unwrap().cursor.next.is_none());
        assert!(runtime.session_history_page("ses_exact", None, 100).is_err());
        server.join().unwrap();
        runtime.shutdown();
    }

    #[test]
    fn session_runtime_routes_preserve_ids_queries_auth_wrappers_and_cursors() {
        let listener = TcpListener::bind(("127.0.0.1", 0)).unwrap();
        let address = listener.local_addr().unwrap();
        let server = thread::spawn(move || {
            let expected = [
                "/api/session/ses_exact/message?order=asc&limit=200",
                "/api/session/active",
                "/api/session/ses_exact/permission",
                "/api/session/ses_exact/form",
                "/api/experimental/session/ses_exact/log?follow=false&after=17",
            ];
            for path in expected {
                let (mut stream, _) = listener.accept().unwrap();
                let mut reader = BufReader::new(stream.try_clone().unwrap());
                let mut request_line = String::new();
                reader.read_line(&mut request_line).unwrap();
                let mut headers = String::new();
                loop {
                    let mut line = String::new();
                    reader.read_line(&mut line).unwrap();
                    if line == "\r\n" {
                        break;
                    }
                    headers.push_str(&line);
                }
                assert_eq!(
                    request_line.split_whitespace().collect::<Vec<_>>(),
                    vec!["GET", path, "HTTP/1.1"]
                );
                assert!(headers.to_ascii_lowercase().contains(&format!(
                    "authorization: basic {}",
                    STANDARD.encode("opencode:secret").to_ascii_lowercase()
                )));
                let body = if path.ends_with("message?order=asc&limit=200") {
                    r#"{"data":[{"id":"m1"}],"cursor":{"previous":null,"next":"3"}}"#
                } else if path.ends_with("/active") {
                    r#"{"data":{"ses_exact":{"type":"running"}}}"#
                } else if path.ends_with("/permission") {
                    r#"{"data":[{"id":"p1"}]}"#
                } else if path.ends_with("/form") {
                    r#"{"data":[{"id":"f1"}]}"#
                } else {
                    "data: {\"seq\":18}\n\n"
                };
                let response = format!(
                    "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
                    body.len(),
                    body
                );
                stream.write_all(response.as_bytes()).unwrap();
            }
        });
        let runtime = Runtime {
            server: Mutex::new(Some(Server {
                info: RuntimeInfo {
                    executable: "fake".into(),
                    version: "2.0.27".into(),
                    base_url: format!("http://{address}"),
                },
                _password: "secret".into(),
                client: api_client("secret").unwrap(),
            })),
            terminals: TerminalManager::default(),
            lifecycle: AtomicU8::new(0),
            lifecycle_gate: Mutex::new(()),
        };
        let history = runtime.session_history("ses_exact", "asc", 500).unwrap();
        assert_eq!(history.session_id, "ses_exact");
        assert_eq!(history.cursor.next.as_deref(), Some("3"));
        assert_eq!(
            runtime
                .session_status("ses_exact")
                .unwrap()
                .active
                .unwrap()
                .kind,
            "running"
        );
        assert_eq!(
            runtime.permissions("ses_exact").unwrap(),
            vec![json!({"id":"p1"})]
        );
        assert_eq!(
            runtime.forms("ses_exact").unwrap(),
            vec![json!({"id":"f1"})]
        );
        assert_eq!(
            runtime
                .durable_session_events("ses_exact", Some("17"), false)
                .unwrap(),
            vec![json!({"seq":18})]
        );
        server.join().unwrap();
        runtime.shutdown();
    }

    fn make_executable(path: &Path) {
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            fs::set_permissions(path, fs::Permissions::from_mode(0o755)).unwrap();
        }
    }
}
