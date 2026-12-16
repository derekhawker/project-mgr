//! Process-launch serialization shared with managed worktree mutations.
use std::sync::{Mutex, MutexGuard, OnceLock};

static GATE: OnceLock<Mutex<()>> = OnceLock::new();

/// Hold across a process start, or across a complete worktree mutation and its
/// activity checks. Poisoning is an error: callers must fail closed.
pub fn lock() -> Result<MutexGuard<'static, ()>, String> {
    GATE.get_or_init(|| Mutex::new(()))
        .lock()
        .map_err(|_| "Runtime launch lock is unavailable.".to_owned())
}
