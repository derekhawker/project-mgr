//! Startup recovery is limited to local durable-state repair. OpenCode
//! reconciliation and terminal attachment belong to exact-session requests.

#[derive(Debug, Default, PartialEq, Eq)]
pub struct StartupRecoveryReport {
    pub cleanup_error: Option<String>,
    pub sessions_error: Option<String>,
}

impl StartupRecoveryReport {
    pub fn failures(&self) -> Vec<String> {
        let mut failures = Vec::new();
        if let Some(error) = &self.cleanup_error {
            failures.push(format!("cleanup recovery: {error}"));
        }
        if let Some(error) = &self.sessions_error {
            failures.push(format!("session reconciliation marking: {error}"));
        }
        failures
    }
}

/// Run only recovery safe to complete without contacting OpenCode or creating
/// PTYs. Each operation is attempted even if the other one fails.
pub fn recover<C, S>(cleanup: C, mark_sessions: S) -> StartupRecoveryReport
where
    C: FnOnce() -> Result<(), String>,
    S: FnOnce() -> Result<(), String>,
{
    StartupRecoveryReport {
        cleanup_error: cleanup().err(),
        sessions_error: mark_sessions().err(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn startup_requeues_cleanup_and_marks_sessions_without_open_code_work() {
        #[derive(Default)]
        struct DurableState {
            cleanup_requeued: bool,
            sessions_reconnecting: bool,
        }
        let state = std::cell::RefCell::new(DurableState::default());

        let report = recover(
            || {
                state.borrow_mut().cleanup_requeued = true;
                Ok(())
            },
            || {
                state.borrow_mut().sessions_reconnecting = true;
                Ok(())
            },
        );

        let state = state.into_inner();
        assert!(state.cleanup_requeued);
        assert!(state.sessions_reconnecting);
        // `recover` accepts only durable-state operations, so OpenCode
        // reconciliation and PTY creation are structurally unavailable here.
        assert!(report.failures().is_empty());
    }

    #[test]
    fn startup_attempts_both_recovery_operations_and_preserves_errors() {
        let mut marking_attempted = false;
        let report = recover(
            || Err("cleanup store unavailable".into()),
            || {
                marking_attempted = true;
                Err("session store unavailable".into())
            },
        );

        assert!(marking_attempted);
        assert_eq!(
            report.failures(),
            [
                "cleanup recovery: cleanup store unavailable",
                "session reconciliation marking: session store unavailable"
            ]
        );
    }
}
