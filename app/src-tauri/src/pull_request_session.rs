//! Orchestration for transient, interactive pull-request explanation sessions.
//! Prompt text is passed through to OpenCode only after the terminal is ready;
//! this module never persists or logs it.

use std::path::Path;

#[derive(Debug, Clone, PartialEq, Eq, serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub struct ExplainChangedLineResult {
    pub session_id: String,
    pub prompt_status: PromptStatus,
}

#[derive(Debug, Clone, PartialEq, Eq, serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub enum PromptStatus {
    Submitted,
    SubmissionFailed,
}

pub trait SessionRuntime {
    fn create(&mut self, title: &str, directory: &Path) -> Result<String, String>;
    fn attach(&mut self, id: &str, directory: &Path) -> Result<(), String>;
    fn wait_until_ready(&mut self, id: &str) -> Result<(), String>;
    fn submit_prompt(&mut self, id: &str, prompt: &str) -> Result<(), String>;
    fn cleanup_terminal(&mut self, id: &str);
    fn delete_session(&mut self, id: &str);
}

pub fn explain_changed_line(
    runtime: &mut impl SessionRuntime,
    directory: &Path,
    title: &str,
    prompt: &str,
) -> Result<ExplainChangedLineResult, String> {
    if prompt.trim().is_empty() || prompt.len() > 64 * 1024 {
        return Err("The selected-line explanation prompt is empty or too large.".into());
    }
    let id = runtime.create(title, directory)?;
    if let Err(error) = runtime.attach(&id, directory) {
        runtime.delete_session(&id);
        return Err(error);
    }
    if let Err(error) = runtime.wait_until_ready(&id) {
        runtime.cleanup_terminal(&id);
        runtime.delete_session(&id);
        return Err(error);
    }
    if let Err(error) = runtime.submit_prompt(&id, prompt) {
        // Keep the attached session available for diagnosis/retry. In particular,
        // do not send a second copy after an ambiguous HTTP failure.
        // The outcome may be ambiguous. Preserve the session and return a
        // structured, deliberately sanitized status; never retry automatically.
        let _ = error;
        return Ok(ExplainChangedLineResult { session_id: id, prompt_status: PromptStatus::SubmissionFailed });
    }
    Ok(ExplainChangedLineResult { session_id: id, prompt_status: PromptStatus::Submitted })
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::cell::RefCell;

    #[derive(Default)]
    struct Fake { calls: RefCell<Vec<String>>, fail: Option<&'static str> }
    impl Fake {
        fn step(&self, name: &str) -> Result<(), String> {
            self.calls.borrow_mut().push(name.into());
            if self.fail == Some(name) { Err(format!("{name} failed")) } else { Ok(()) }
        }
    }
    impl SessionRuntime for Fake {
        fn create(&mut self, _: &str, _: &Path) -> Result<String, String> { self.step("create")?; Ok("session-1".into()) }
        fn attach(&mut self, _: &str, _: &Path) -> Result<(), String> { self.step("attach") }
        fn wait_until_ready(&mut self, _: &str) -> Result<(), String> { self.step("ready") }
        fn submit_prompt(&mut self, _: &str, _: &str) -> Result<(), String> { self.step("prompt") }
        fn cleanup_terminal(&mut self, _: &str) { let _ = self.step("cleanup"); }
        fn delete_session(&mut self, _: &str) { let _ = self.step("delete"); }
    }

    #[test]
    fn prompt_is_sent_only_after_attach_and_readiness() {
        let mut runtime = Fake::default();
        assert_eq!(explain_changed_line(&mut runtime, Path::new("/checkout"), "Explain line", "private prompt").unwrap(), ExplainChangedLineResult { session_id: "session-1".into(), prompt_status: PromptStatus::Submitted });
        assert_eq!(*runtime.calls.borrow(), ["create", "attach", "ready", "prompt"]);
    }

    #[test]
    fn failed_attach_or_readiness_never_sends_prompt_and_cleans_up() {
        for (failure, expected) in [
            ("attach", vec!["create", "attach", "delete"]),
            ("ready", vec!["create", "attach", "ready", "cleanup", "delete"]),
        ] {
            let mut runtime = Fake { fail: Some(failure), ..Fake::default() };
            assert!(explain_changed_line(&mut runtime, Path::new("/checkout"), "Explain line", "private prompt").is_err());
            assert_eq!(*runtime.calls.borrow(), expected);
        }
    }

    #[test]
    fn rejects_invalid_prompt_before_creating_a_session() {
        let mut runtime = Fake::default();
        assert!(explain_changed_line(&mut runtime, Path::new("/checkout"), "Explain line", " ").is_err());
        assert!(runtime.calls.borrow().is_empty());
    }

    #[test]
    fn failed_prompt_submission_returns_retained_session_and_sanitized_state_without_retry() {
        let mut runtime = Fake { fail: Some("prompt"), ..Fake::default() };
        let result = explain_changed_line(&mut runtime, Path::new("/checkout"), "Explain line", "secret prompt").unwrap();
        assert_eq!(result, ExplainChangedLineResult { session_id: "session-1".into(), prompt_status: PromptStatus::SubmissionFailed });
        assert_eq!(*runtime.calls.borrow(), ["create", "attach", "ready", "prompt"]);
    }
}
