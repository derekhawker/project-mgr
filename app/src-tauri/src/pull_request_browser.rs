//! Pure state transitions for the pull request list. I/O and binding validation
//! belong to the caller; request tokens must accompany asynchronous completions.

use crate::pull_requests::{PullRequest, PullRequestFilters, PullRequestPage};
use serde::{Deserialize, Serialize};
use std::collections::BTreeSet;

#[derive(Clone, Debug, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Candidate {
    pub workspace_id: String,
    pub workspace_name: String,
    pub repository_id: String,
    pub repository_name_with_owner: String,
    /// The discovery layer has already applied ticket recency rules.
    pub has_eligible_tickets: bool,
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", deny_unknown_fields)]
pub struct CandidateKey {
    pub workspace_id: String,
    pub repository_id: String,
}

impl Candidate {
    fn key(&self) -> CandidateKey {
        CandidateKey {
            workspace_id: self.workspace_id.clone(),
            repository_id: self.repository_id.clone(),
        }
    }
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Scope {
    #[default]
    Recent,
    All,
}

/// An immutable snapshot for a worker. The token is opaque to callers.
#[derive(Clone, Debug)]
pub struct ListRequest {
    token: u64,
    pub candidate: CandidateKey,
    pub repository_name_with_owner: String,
    pub filters: PullRequestFilters,
    pub cursor: Option<String>,
    append: bool,
}

pub struct PullRequestBrowser {
    candidates: Vec<Candidate>,
    scope: Scope,
    selected: Option<CandidateKey>,
    filters: PullRequestFilters,
    authors: BTreeSet<String>,
    rows: Vec<PullRequest>,
    cursor: Option<String>,
    has_more: bool,
    total_count: Option<u64>,
    search_limit_reached: bool,
    loading: bool,
    stale: bool,
    error: Option<String>,
    generation: u64,
    revision: u64,
    pending: Option<ListRequest>,
}

impl Default for PullRequestBrowser {
    fn default() -> Self {
        Self {
            candidates: Vec::new(),
            scope: Scope::Recent,
            selected: None,
            filters: PullRequestFilters::default(),
            authors: BTreeSet::new(),
            rows: Vec::new(),
            cursor: None,
            has_more: false,
            total_count: None,
            search_limit_reached: false,
            loading: false,
            stale: false,
            error: None,
            generation: 0,
            revision: 0,
            pending: None,
        }
    }
}

impl PullRequestBrowser {
    pub fn snapshot(&self) -> serde_json::Value {
        serde_json::json!({
            "revision": self.revision,
            "candidates": self.candidates().collect::<Vec<_>>(),
            "scope": self.scope, "selected": self.selected,
            "filters": self.filters, "authors": self.authors,
            "rows": self.rows, "cursor": self.cursor, "hasMore": self.has_more,
            "totalCount": self.total_count, "searchLimitReached": self.search_limit_reached,
            "loading": self.loading, "stale": self.stale, "error": self.error,
        })
    }
    fn changed(&mut self) {
        self.revision = self
            .revision
            .checked_add(1)
            .expect("PR browser revision exhausted");
    }
    fn invalidate(&mut self) {
        self.pending = None;
        self.generation = self
            .generation
            .checked_add(1)
            .expect("PR browser generation exhausted");
        self.loading = false;
    }

    fn clear_list(&mut self, clear_authors: bool) {
        self.invalidate();
        self.rows.clear();
        self.cursor = None;
        self.has_more = false;
        self.total_count = None;
        self.search_limit_reached = false;
        self.stale = false;
        self.error = None;
        if clear_authors {
            self.authors.clear();
        }
    }

    fn eligible(&self, candidate: &Candidate) -> bool {
        self.scope == Scope::All || candidate.has_eligible_tickets
    }

    pub fn candidates(&self) -> impl Iterator<Item = &Candidate> {
        self.candidates
            .iter()
            .filter(|candidate| self.eligible(candidate))
    }
    pub fn scope(&self) -> Scope {
        self.scope
    }
    pub fn selected(&self) -> Option<&CandidateKey> {
        self.selected.as_ref()
    }
    pub fn filters(&self) -> &PullRequestFilters {
        &self.filters
    }
    pub fn rows(&self) -> &[PullRequest] {
        &self.rows
    }
    pub fn authors(&self) -> impl Iterator<Item = &str> {
        self.authors.iter().map(String::as_str)
    }
    pub fn cursor(&self) -> Option<&str> {
        self.cursor.as_deref()
    }
    pub fn has_more(&self) -> bool {
        self.has_more
    }
    pub fn total_count(&self) -> Option<u64> {
        self.total_count
    }
    pub fn search_limit_reached(&self) -> bool {
        self.search_limit_reached
    }
    pub fn loading(&self) -> bool {
        self.loading
    }
    pub fn stale(&self) -> bool {
        self.stale
    }
    pub fn error(&self) -> Option<&str> {
        self.error.as_deref()
    }

    /// Replacing discovered candidates invalidates in-flight work, even if the
    /// keys are unchanged: the repository binding may have changed.
    pub fn set_candidates(&mut self, candidates: Vec<Candidate>) {
        self.changed();
        self.candidates = candidates;
        if !self
            .selected
            .as_ref()
            .is_some_and(|key| self.candidates().any(|c| c.key() == *key))
        {
            self.selected = None;
        }
        self.clear_list(true);
    }

    pub fn set_scope(&mut self, scope: Scope) {
        self.changed();
        self.scope = scope;
        if !self
            .selected
            .as_ref()
            .is_some_and(|key| self.candidates().any(|c| c.key() == *key))
            && self.selected.is_some()
        {
            self.selected = None;
            self.clear_list(true);
        }
    }

    /// Reject an ineligible or unknown key without changing the selection.
    pub fn select(&mut self, key: Option<CandidateKey>) -> bool {
        if key
            .as_ref()
            .is_some_and(|key| !self.candidates().any(|c| c.key() == *key))
        {
            return false;
        }
        if self.selected != key {
            self.changed();
            self.selected = key;
            self.clear_list(true);
        }
        true
    }

    /// Filters immediately invalidate the old cursor and any pending request.
    /// Existing rows and pagination affordance remain visible but stale until a
    /// fresh first page succeeds. The old cursor is never usable.
    pub fn set_filters(&mut self, filters: PullRequestFilters) {
        self.changed();
        self.filters = filters;
        self.invalidate();
        self.cursor = None;
        self.total_count = None;
        self.search_limit_reached = false;
        self.stale = !self.rows.is_empty() || self.has_more;
        self.error = None;
    }

    pub fn begin_refresh(&mut self) -> Option<ListRequest> {
        let candidate = self.selected.clone()?;
        let repository_name_with_owner = self
            .candidates()
            .find(|item| item.key() == candidate)?
            .repository_name_with_owner
            .clone();
        self.changed();
        self.invalidate();
        self.cursor = None;
        self.total_count = None;
        self.search_limit_reached = false;
        self.stale = !self.rows.is_empty() || self.has_more;
        self.loading = true;
        self.error = None;
        Some(ListRequest {
            token: self.generation,
            candidate,
            repository_name_with_owner,
            filters: self.filters.clone(),
            cursor: None,
            append: false,
        })
    }

    pub fn begin_next_page(&mut self) -> Option<ListRequest> {
        if self.loading || self.stale || !self.has_more {
            return None;
        }
        let candidate = self.selected.clone()?;
        let repository_name_with_owner = self
            .candidates()
            .find(|item| item.key() == candidate)?
            .repository_name_with_owner
            .clone();
        let cursor = self.cursor.clone()?;
        self.changed();
        self.invalidate();
        self.loading = true;
        self.error = None;
        Some(ListRequest {
            token: self.generation,
            candidate,
            repository_name_with_owner,
            filters: self.filters.clone(),
            cursor: Some(cursor),
            append: true,
        })
    }

    /// Store only the latest unclaimed request; the client receives no request data.
    pub fn queue(&mut self, request: ListRequest) -> u64 {
        let token = request.token;
        self.pending = Some(request);
        token
    }

    /// Claim after acquiring the worker permit, so invalidated queued work never starts.
    pub fn claim(&mut self, token: u64) -> Option<ListRequest> {
        if self.loading
            && self.generation == token
            && self
                .pending
                .as_ref()
                .is_some_and(|request| request.token == token)
        {
            self.pending.take()
        } else {
            None
        }
    }

    pub fn is_current(&self, request: &ListRequest) -> bool {
        self.loading && self.generation == request.token
    }

    /// Recover a rejected fetch whether it was queued or already claimed.
    pub fn fail_fetch(&mut self, token: u64) -> bool {
        if !self.loading || self.generation != token {
            return false;
        }
        self.changed();
        self.invalidate();
        self.error = Some("Pull request loading failed. Please try again.".into());
        true
    }

    /// Returns false for superseded or duplicate completions. Errors are supplied
    /// by the orchestration layer and should be safe for display.
    pub fn complete(
        &mut self,
        request: &ListRequest,
        result: Result<PullRequestPage, String>,
    ) -> bool {
        if !self.loading || request.token != self.generation {
            return false;
        }
        self.changed();
        self.loading = false;
        match result {
            Err(error) => self.error = Some(error),
            Ok(page) => {
                // Defend the state machine against an invalid page from any caller.
                if page.has_next_page
                    && page
                        .end_cursor
                        .as_ref()
                        .is_none_or(|cursor| cursor.is_empty())
                {
                    self.error =
                        Some("GitHub returned an invalid pull request page cursor.".into());
                    return true;
                }
                for pr in &page.pull_requests {
                    if let Some(author) = &pr.author {
                        if !author.login.is_empty() {
                            self.authors.insert(author.login.clone());
                        }
                    }
                }
                if request.append {
                    self.rows.extend(page.pull_requests);
                } else {
                    self.rows = page.pull_requests;
                }
                self.cursor = if page.has_next_page {
                    page.end_cursor
                } else {
                    None
                };
                self.has_more = page.has_next_page;
                self.total_count = Some(page.total_count);
                self.search_limit_reached = page.search_limit_reached;
                self.stale = false;
                self.error = None;
            }
        }
        true
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn candidate(id: &str, eligible: bool) -> Candidate {
        Candidate {
            workspace_id: id.into(),
            workspace_name: id.into(),
            repository_id: "repo".into(),
            repository_name_with_owner: "owner/repo".into(),
            has_eligible_tickets: eligible,
        }
    }
    fn page(cursor: Option<&str>) -> PullRequestPage {
        PullRequestPage {
            pull_requests: vec![],
            total_count: 2,
            has_next_page: cursor.is_some(),
            end_cursor: cursor.map(str::to_owned),
            search_limit_reached: false,
        }
    }

    #[test]
    fn scope_rejects_ineligible_selection_and_invalidates_on_narrowing() {
        let mut state = PullRequestBrowser::default();
        let other = candidate("other", false);
        state.set_candidates(vec![candidate("recent", true), other.clone()]);
        assert_eq!(state.candidates().count(), 1);
        assert!(!state.select(Some(other.key())));
        state.set_scope(Scope::All);
        assert!(state.select(Some(other.key())));
        let request = state.begin_refresh().unwrap();
        state.set_scope(Scope::Recent);
        assert!(state.selected().is_none());
        assert!(!state.complete(&request, Ok(page(None))));
    }

    #[test]
    fn pagination_and_filter_changes_reject_stale_and_duplicate_completions() {
        let mut state = PullRequestBrowser::default();
        let c = candidate("one", true);
        state.set_candidates(vec![c.clone()]);
        state.select(Some(c.key()));
        let first = state.begin_refresh().unwrap();
        assert!(state.complete(&first, Ok(page(Some("next")))));
        assert!(!state.complete(&first, Ok(page(None))));
        let next = state.begin_next_page().unwrap();
        assert_eq!(next.cursor.as_deref(), Some("next"));
        state.set_filters(PullRequestFilters::default());
        assert!(!state.complete(&next, Ok(page(None))));
        assert!(state.begin_next_page().is_none());
        assert!(state.begin_refresh().unwrap().cursor.is_none());
    }

    #[test]
    fn stale_pagination_remains_visible_but_cannot_fetch_the_old_cursor() {
        let mut state = PullRequestBrowser::default();
        let c = candidate("one", true);
        state.set_candidates(vec![c.clone()]);
        state.select(Some(c.key()));
        let first = state.begin_refresh().unwrap();
        // Even an empty page can advertise a next page.
        assert!(state.complete(&first, Ok(page(Some("old")))));

        state.set_filters(PullRequestFilters::default());
        assert_eq!(state.snapshot()["hasMore"], true);
        assert_eq!(state.snapshot()["stale"], true);
        assert!(state.cursor().is_none());
        assert!(state.begin_next_page().is_none());

        let refresh = state.begin_refresh().unwrap();
        assert!(refresh.cursor.is_none());
        assert_eq!(state.snapshot()["hasMore"], true);
        assert_eq!(state.snapshot()["loading"], true);
        assert!(state.begin_next_page().is_none());
        assert!(state.complete(&refresh, Err("failed".into())));
        assert_eq!(state.snapshot()["hasMore"], true);
        assert_eq!(state.snapshot()["stale"], true);
        assert!(state.begin_next_page().is_none());

        let retry = state.begin_refresh().unwrap();
        assert!(state.complete(&retry, Ok(page(Some("new")))));
        assert!(!state.stale());
        assert_eq!(
            state.begin_next_page().unwrap().cursor.as_deref(),
            Some("new")
        );
        let refresh = state.begin_refresh().unwrap();
        assert!(state.complete(&refresh, Ok(page(None))));
        assert_eq!(state.snapshot()["hasMore"], false);
        assert!(state.begin_next_page().is_none());
    }

    #[test]
    fn failed_append_can_retry_but_refresh_invalidates_old_work() {
        let mut state = PullRequestBrowser::default();
        let c = candidate("one", true);
        state.set_candidates(vec![c.clone()]);
        state.select(Some(c.key()));
        let first = state.begin_refresh().unwrap();
        state.complete(&first, Ok(page(Some("next"))));
        let next = state.begin_next_page().unwrap();
        state.complete(&next, Err("failed".into()));
        assert_eq!(state.error(), Some("failed"));
        let retry = state.begin_next_page().unwrap();
        let refresh = state.begin_refresh().unwrap();
        assert!(!state.complete(&retry, Ok(page(None))));
        assert!(state.complete(&refresh, Ok(page(None))));
        assert!(!state.has_more());
    }

    #[test]
    fn rejected_fetch_recovery_is_token_scoped_and_allows_retry() {
        let mut state = PullRequestBrowser::default();
        let c = candidate("one", true);
        state.set_candidates(vec![c.clone()]);
        state.select(Some(c.key()));
        let first = state.begin_refresh().unwrap();
        let token = state.queue(first.clone());
        assert!(state.claim(token).is_some());
        assert!(state.fail_fetch(token));
        assert!(!state.loading());
        assert!(state.error().is_some());
        assert!(!state.complete(&first, Ok(page(None))));
        let next = state.begin_refresh().unwrap();
        let next_token = state.queue(next.clone());
        let revision = state.revision;
        assert!(!state.fail_fetch(token));
        assert_eq!(state.revision, revision);
        assert!(state.loading());
        assert!(state.claim(next_token).is_some());
        assert!(state.complete(&next, Ok(page(None))));
        assert!(!state.loading());
    }

    #[test]
    fn authors_accumulate_across_pages_and_filters_but_not_repositories() {
        let mut state = PullRequestBrowser::default();
        let c = candidate("one", true);
        let other = candidate("two", true);
        state.set_candidates(vec![c.clone(), other.clone()]);
        state.select(Some(c.key()));
        let mut result = page(None);
        result.pull_requests.push(
            serde_json::from_value(serde_json::json!({
                "number": 1, "title": "PR", "url": "url", "state": "OPEN",
                "isDraft": false, "createdAt": "now", "updatedAt": "now",
                "author": {"login": "alice"}, "baseRefName": "main",
                "baseRefOid": "base", "baseRepository": null,
                "headRefName": "branch", "headRefOid": "head", "headRepository": null
            }))
            .unwrap(),
        );
        let first = state.begin_refresh().unwrap();
        state.complete(&first, Ok(result));
        state.set_filters(PullRequestFilters::default());
        assert_eq!(state.authors().collect::<Vec<_>>(), vec!["alice"]);
        state.select(Some(other.key()));
        assert_eq!(state.authors().count(), 0);
    }
}
