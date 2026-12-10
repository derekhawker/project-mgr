//! Bounded, server-side GitHub pull request search. No local Git operations occur here.
//! GitHub search exposes at most 1,000 results; callers should narrow filters when
//! `search_limit_reached` is true. Cursors are valid only for the same filters.

use serde::{Deserialize, Serialize};
use std::io::{Read, Seek, SeekFrom};
use std::path::Path;
use std::process::{Command, Stdio};
use std::time::{Duration, Instant};

#[cfg(unix)]
use std::os::unix::process::CommandExt;

// Keep the child unreaped until its group is terminated: otherwise its PID can
// be reused as an unrelated process group ID before killpg is called.
#[cfg(unix)]
fn child_finished(child: &mut std::process::Child) -> std::io::Result<bool> {
    let mut info: libc::siginfo_t = unsafe { std::mem::zeroed() };
    let result = unsafe {
        libc::waitid(
            libc::P_PID,
            child.id(),
            &mut info,
            libc::WEXITED | libc::WNOHANG | libc::WNOWAIT,
        )
    };
    if result == -1 {
        return Err(std::io::Error::last_os_error());
    }
    Ok(unsafe { info.si_pid() } != 0)
}

const PAGE_SIZE: u32 = 50;
const GH_TIMEOUT: Duration = Duration::from_secs(30);
const MAX_RESPONSE_BYTES: u64 = 8 * 1024 * 1024;

/// Run a non-interactive gh API request with a deadline. A file rather than a
/// pipe ensures a full stdout pipe or an inherited descriptor cannot block reap.
pub(crate) fn gh_api_output(command: &mut Command) -> Result<Vec<u8>, String> {
    gh_api_output_with_timeout(command, GH_TIMEOUT)
}

#[cfg(not(unix))]
fn child_finished(child: &mut std::process::Child) -> std::io::Result<bool> {
    child.try_wait().map(|status| status.is_some())
}

fn gh_api_output_with_timeout(command: &mut Command, timeout: Duration) -> Result<Vec<u8>, String> {
    let mut stdout = tempfile::tempfile().map_err(|_| "Could not prepare GitHub CLI response.")?;
    let output_file = stdout
        .try_clone()
        .map_err(|_| "Could not prepare GitHub CLI response.")?;
    #[cfg(unix)]
    command.process_group(0);
    let mut child = command
        .env("GH_PROMPT_DISABLED", "1")
        .stdin(Stdio::null())
        .stdout(Stdio::from(output_file))
        .stderr(Stdio::null())
        .spawn()
        .map_err(|_| "Could not start GitHub CLI. Install gh and sign in to github.com.")?;
    let deadline = Instant::now() + timeout;
    let status = loop {
        if stdout
            .metadata()
            .map(|m| m.len() > MAX_RESPONSE_BYTES)
            .unwrap_or(true)
        {
            terminate_gh(&mut child);
            let _ = child.wait();
            return Err("GitHub CLI response was too large or could not be read.".into());
        }
        let finished = child_finished(&mut child);
        match finished {
            Ok(true) => {
                #[cfg(unix)]
                terminate_gh(&mut child);
                break child.wait().map_err(|_| "Could not wait for GitHub CLI.")?;
            }
            Ok(false) if Instant::now() < deadline => std::thread::sleep(Duration::from_millis(20)),
            Ok(false) => {
                terminate_gh(&mut child);
                let _ = child.wait();
                return Err(
                    "GitHub CLI request timed out. Check network connectivity and try again."
                        .into(),
                );
            }
            Err(_) => {
                terminate_gh(&mut child);
                let _ = child.wait();
                return Err("Could not wait for GitHub CLI.".into());
            }
        }
    };
    if !status.success() {
        return Err("GitHub CLI request failed. Check authentication, repository access, and network connectivity.".into());
    }
    stdout
        .seek(SeekFrom::Start(0))
        .map_err(|_| "Could not read GitHub CLI response.")?;
    let mut bytes = Vec::new();
    stdout
        .take(MAX_RESPONSE_BYTES + 1)
        .read_to_end(&mut bytes)
        .map_err(|_| "Could not read GitHub CLI response.")?;
    if bytes.len() as u64 > MAX_RESPONSE_BYTES {
        return Err("GitHub CLI response was too large.".into());
    }
    Ok(bytes)
}

fn terminate_gh(child: &mut std::process::Child) {
    #[cfg(unix)]
    unsafe {
        libc::kill(-(child.id() as libc::pid_t), libc::SIGKILL);
    }
    let _ = child.kill();
}
const QUERY: &str = r#"query($search: String!, $first: Int!, $after: String) {
  search(query: $search, type: ISSUE, first: $first, after: $after) {
    issueCount
    pageInfo { hasNextPage endCursor }
    nodes { __typename ... on PullRequest {
      number title url state isDraft createdAt updatedAt
      author { login }
      baseRefName baseRefOid baseRepository { nameWithOwner }
      headRefName headRefOid headRepository { nameWithOwner }
    } }
  }
}"#;

#[derive(Debug, Clone, Copy, Default, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum PullRequestState {
    #[default]
    Open,
    Closed,
    Merged,
    All,
}

#[derive(Debug, Clone, Copy, Default, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum DraftFilter {
    All,
    Draft,
    #[default]
    Ready,
}

#[derive(Debug, Clone, Copy, Default, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum PullRequestSort {
    #[default]
    RecentlyUpdated,
    LeastRecentlyUpdated,
    Newest,
    Oldest,
}

#[derive(Debug, Clone, Default, Deserialize, Serialize)]
#[serde(rename_all = "camelCase", deny_unknown_fields)]
pub struct PullRequestFilters {
    #[serde(default)]
    pub state: PullRequestState,
    #[serde(default)]
    pub author: Option<String>,
    #[serde(default)]
    pub draft: DraftFilter,
    #[serde(default)]
    pub sort: PullRequestSort,
}

#[derive(Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct PullRequest {
    pub number: u64,
    pub title: String,
    pub url: String,
    pub state: String,
    pub is_draft: bool,
    pub created_at: String,
    pub updated_at: String,
    pub author: Option<Author>,
    pub base_ref_name: String,
    pub base_ref_oid: String,
    pub base_repository: Option<Repository>,
    pub head_ref_name: String,
    pub head_ref_oid: String,
    pub head_repository: Option<Repository>,
}

#[derive(Debug, Deserialize, Serialize)]
pub struct Author {
    pub login: String,
}

#[derive(Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Repository {
    pub name_with_owner: String,
}

#[derive(Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct PullRequestPage {
    pub pull_requests: Vec<PullRequest>,
    pub total_count: u64,
    pub has_next_page: bool,
    pub end_cursor: Option<String>,
    pub search_limit_reached: bool,
}

#[derive(Deserialize)]
struct Response {
    data: Option<Data>,
    #[serde(default)]
    errors: Vec<serde_json::Value>,
}
#[derive(Deserialize)]
struct Data {
    search: Search,
}
#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct Search {
    issue_count: u64,
    page_info: PageInfo,
    nodes: Vec<Option<SearchNode>>,
}
#[derive(Deserialize)]
#[serde(tag = "__typename")]
enum SearchNode {
    PullRequest(PullRequest),
    #[serde(other)]
    Other,
}
#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct PageInfo {
    has_next_page: bool,
    end_cursor: Option<String>,
}

// GitHub owner, repository and author tokens cannot contain query syntax.
fn valid_token(value: &str, max: usize, dots: bool) -> bool {
    !value.is_empty()
        && value.len() <= max
        && value != "."
        && value != ".."
        && value
            .bytes()
            .all(|b| b.is_ascii_alphanumeric() || b == b'-' || b == b'_' || (dots && b == b'.'))
}

fn search_query(owner: &str, repo: &str, filters: &PullRequestFilters) -> Result<String, String> {
    if !valid_token(owner, 100, false) || !valid_token(repo, 100, true) {
        return Err("Invalid GitHub repository owner or name.".into());
    }
    let mut query = format!("repo:{owner}/{repo} is:pr");
    match filters.state {
        PullRequestState::Open => query.push_str(" is:open"),
        PullRequestState::Closed => query.push_str(" is:closed is:unmerged"),
        PullRequestState::Merged => query.push_str(" is:merged"),
        PullRequestState::All => {}
    }
    if let Some(author) = &filters.author {
        // GitHub's search syntax addresses integration accounts as app/NAME,
        // while GraphQL returns their author login as NAME[bot].
        let (name, bot) = match author.strip_suffix("[bot]") {
            Some(name) => (name, true),
            None => (author.as_str(), false),
        };
        if !valid_token(name, 100, false) {
            return Err("Invalid GitHub author.".into());
        }
        if bot {
            query.push_str(&format!(" author:app/{name}"));
        } else {
            query.push_str(&format!(" author:{name}"));
        }
    }
    match filters.draft {
        DraftFilter::All => {}
        DraftFilter::Draft => query.push_str(" draft:true"),
        DraftFilter::Ready => query.push_str(" draft:false"),
    }
    query.push_str(match filters.sort {
        PullRequestSort::RecentlyUpdated => " sort:updated-desc",
        PullRequestSort::LeastRecentlyUpdated => " sort:updated-asc",
        PullRequestSort::Newest => " sort:created-desc",
        PullRequestSort::Oldest => " sort:created-asc",
    });
    Ok(query)
}

fn parse_response(bytes: &[u8]) -> Result<PullRequestPage, String> {
    let response: Response = serde_json::from_slice(bytes)
        .map_err(|_| "GitHub returned an invalid pull request response.".to_string())?;
    if !response.errors.is_empty() {
        return Err("GitHub could not complete the pull request search.".into());
    }
    let search = response
        .data
        .ok_or("GitHub returned no pull request data.")?
        .search;
    if search.page_info.has_next_page && search.page_info.end_cursor.is_none() {
        return Err("GitHub returned an invalid pull request page cursor.".into());
    }
    Ok(PullRequestPage {
        pull_requests: search
            .nodes
            .into_iter()
            .filter_map(|node| match node {
                Some(SearchNode::PullRequest(pr)) => Some(pr),
                _ => None,
            })
            .collect(),
        total_count: search.issue_count,
        has_next_page: search.page_info.has_next_page,
        end_cursor: search.page_info.end_cursor,
        search_limit_reached: search.issue_count > 1000,
    })
}

/// Fetch one page using the supplied gh executable. Run this blocking function off
/// the UI thread. `cursor` must come from the previous page with the same filters.
pub fn list_pull_requests(
    gh: &Path,
    owner: &str,
    repo: &str,
    filters: &PullRequestFilters,
    cursor: Option<&str>,
) -> Result<PullRequestPage, String> {
    let search = search_query(owner, repo, filters)?;
    if cursor.is_some_and(|value| {
        value.is_empty() || value.len() > 4096 || value.chars().any(char::is_control)
    }) {
        return Err("Invalid pull request page cursor.".into());
    }
    let mut command = Command::new(gh);
    command.args([
        "api",
        "graphql",
        "--hostname",
        "github.com",
        "-f",
        &format!("query={QUERY}"),
        "-f",
        &format!("search={search}"),
        "-F",
        &format!("first={PAGE_SIZE}"),
    ]);
    if let Some(cursor) = cursor {
        command.args(["-f", &format!("after={cursor}")]);
    }
    parse_response(&gh_api_output(&mut command)?)
}

#[cfg(test)]
mod tests {
    use super::*;

    // Invoked as a subprocess by the containment test, not by the test runner.
    #[test]
    fn gh_descendant_fixture() {
        let Ok(mode) = std::env::var("GH_CONTAINMENT_FIXTURE") else {
            return;
        };
        if mode == "output" {
            assert_eq!(std::env::var("GH_PROMPT_DISABLED").unwrap(), "1");
            println!("fixture response");
        } else if mode == "stall" {
            std::thread::sleep(Duration::from_secs(10));
        } else if mode == "parent" {
            Command::new(std::env::current_exe().unwrap())
                .args([
                    "--exact",
                    "pull_requests::tests::gh_descendant_fixture",
                    "--nocapture",
                ])
                .env("GH_CONTAINMENT_FIXTURE", "descendant")
                .spawn()
                .unwrap();
        } else {
            std::thread::sleep(Duration::from_millis(700));
            std::fs::write(std::env::var_os("GH_CONTAINMENT_MARKER").unwrap(), b"alive").unwrap();
            println!("descendant retained stdout");
        }
    }

    #[test]
    fn gh_runs_and_times_out_without_a_shell() {
        let fixture = |mode| {
            let mut command = Command::new(std::env::current_exe().unwrap());
            command
                .args([
                    "--exact",
                    "pull_requests::tests::gh_descendant_fixture",
                    "--nocapture",
                ])
                .env("GH_CONTAINMENT_FIXTURE", mode);
            command
        };
        let output =
            gh_api_output_with_timeout(&mut fixture("output"), Duration::from_secs(3)).unwrap();
        assert!(String::from_utf8(output)
            .unwrap()
            .contains("fixture response"));
        let start = Instant::now();
        let error = gh_api_output_with_timeout(&mut fixture("stall"), Duration::from_millis(100))
            .unwrap_err();
        assert!(error.contains("timed out"));
        assert!(start.elapsed() < Duration::from_secs(3));
    }

    #[cfg(unix)]
    #[test]
    fn gh_stops_descendant_holding_stdout_after_parent_exits() {
        let dir = tempfile::tempdir().unwrap();
        let marker = dir.path().join("descendant");
        let mut command = Command::new(std::env::current_exe().unwrap());
        command
            .args([
                "--exact",
                "pull_requests::tests::gh_descendant_fixture",
                "--nocapture",
            ])
            .env("GH_CONTAINMENT_FIXTURE", "parent")
            .env("GH_CONTAINMENT_MARKER", &marker);
        gh_api_output_with_timeout(&mut command, Duration::from_secs(3)).unwrap();
        std::thread::sleep(Duration::from_secs(1));
        assert!(!marker.exists(), "descendant survived its parent");
    }

    #[cfg(unix)]
    #[test]
    fn gh_deadline_kills_and_reaps_stalled_child_without_exposing_stderr() {
        let start = Instant::now();
        let mut command = Command::new("sh");
        command.args(["-c", "echo secret >&2; exec sleep 10"]);
        let error =
            gh_api_output_with_timeout(&mut command, Duration::from_millis(100)).unwrap_err();
        assert!(error.contains("timed out"));
        assert!(!error.contains("secret"));
        assert!(start.elapsed() < Duration::from_secs(3));
    }

    #[cfg(unix)]
    #[test]
    fn gh_collects_large_output_and_disables_prompts() {
        let mut command = Command::new("sh");
        command.args([
            "-c",
            "[ \"$GH_PROMPT_DISABLED\" = 1 ] || exit 1; head -c 131072 /dev/zero",
        ]);
        let output = gh_api_output_with_timeout(&mut command, Duration::from_secs(3)).unwrap();
        assert_eq!(output.len(), 131072);
    }

    #[test]
    fn default_filters_exclude_drafts() {
        for f in [
            PullRequestFilters::default(),
            serde_json::from_str("{}").unwrap(),
        ] {
            assert_eq!(
                search_query("acme", "repo", &f).unwrap(),
                "repo:acme/repo is:pr is:open draft:false sort:updated-desc"
            );
        }
    }

    #[test]
    fn bot_logins_use_integration_search_without_allowing_query_injection() {
        let mut filters = PullRequestFilters::default();
        filters.author = Some("dependabot[bot]".into());
        assert!(search_query("acme", "repo", &filters)
            .unwrap()
            .contains(" author:app/dependabot "));
        filters.author = Some("alice".into());
        assert!(search_query("acme", "repo", &filters)
            .unwrap()
            .contains(" author:alice "));
        for invalid in [
            "[bot]",
            "x[bot] is:open",
            "x[bot][bot]",
            "x]is:open[bot]",
            "app/dependabot",
            "x\"[bot]",
        ] {
            filters.author = Some(invalid.into());
            assert!(
                search_query("acme", "repo", &filters).is_err(),
                "accepted {invalid}"
            );
        }
    }

    #[test]
    fn preference_wire_values_map_to_search_qualifiers() {
        for (field, value, expected) in [
            ("state", "open", "is:open"),
            ("state", "closed", "is:closed is:unmerged"),
            ("state", "merged", "is:merged"),
            ("state", "all", "is:pr"),
            ("draft", "all", "is:open sort:"),
            ("draft", "draft", "draft:true"),
            ("draft", "ready", "draft:false"),
            ("sort", "recentlyUpdated", "sort:updated-desc"),
            ("sort", "leastRecentlyUpdated", "sort:updated-asc"),
            ("sort", "newest", "sort:created-desc"),
            ("sort", "oldest", "sort:created-asc"),
        ] {
            let input = serde_json::json!({field: value});
            let filters: PullRequestFilters = serde_json::from_value(input).unwrap();
            assert_eq!(serde_json::to_value(&filters).unwrap()[field], value);
            assert!(
                search_query("acme", "repo", &filters)
                    .unwrap()
                    .contains(expected),
                "{field}={value}"
            );
        }
    }

    #[test]
    fn filters_are_server_side_and_reject_query_injection() {
        let mut f = PullRequestFilters {
            state: PullRequestState::Merged,
            author: Some("alice".into()),
            draft: DraftFilter::Ready,
            sort: PullRequestSort::Oldest,
        };
        assert_eq!(
            search_query("acme", "repo", &f).unwrap(),
            "repo:acme/repo is:pr is:merged author:alice draft:false sort:created-asc"
        );
        f.author = Some("alice is:open".into());
        assert!(search_query("acme", "repo", &f).is_err());
        assert!(search_query("acme/other", "repo", &PullRequestFilters::default()).is_err());
    }

    #[test]
    fn parses_metadata_and_reports_search_cap() {
        let json = br#"{"data":{"search":{"issueCount":1001,"pageInfo":{"hasNextPage":true,"endCursor":"next"},"nodes":[{"__typename":"PullRequest","number":3,"title":"Example","url":"https://github.com/acme/repo/pull/3","state":"OPEN","isDraft":false,"createdAt":"now","updatedAt":"now","author":{"login":"alice"},"baseRefName":"main","baseRefOid":"abc","baseRepository":{"nameWithOwner":"acme/repo"},"headRefName":"branch","headRefOid":"def","headRepository":null}]}}}"#;
        let page = parse_response(json).unwrap();
        assert!(page.search_limit_reached && page.has_next_page);
        assert_eq!(page.end_cursor.as_deref(), Some("next"));
        assert_eq!(
            page.pull_requests[0].author.as_ref().unwrap().login,
            "alice"
        );
        assert!(page.pull_requests[0].head_repository.is_none());
    }

    #[test]
    fn rejects_graphql_errors_and_missing_next_cursor() {
        assert!(parse_response(br#"{"errors":[{"message":"secret"}]}"#).is_err());
        assert!(parse_response(br#"{"data":{"search":{"issueCount":1,"pageInfo":{"hasNextPage":true,"endCursor":null},"nodes":[]}}}"#).is_err());
    }

    #[test]
    fn skips_null_and_non_pull_request_nodes_but_keeps_page_info() {
        let json = br#"{"data":{"search":{"issueCount":3,"pageInfo":{"hasNextPage":true,"endCursor":"next"},"nodes":[null,{"__typename":"Issue"},{"__typename":"PullRequest","number":3,"title":"Example","url":"https://github.com/acme/repo/pull/3","state":"OPEN","isDraft":false,"createdAt":"now","updatedAt":"now","author":null,"baseRefName":"main","baseRefOid":"abc","baseRepository":null,"headRefName":"branch","headRefOid":"def","headRepository":null}]}}}"#;
        let page = parse_response(json).unwrap();
        assert_eq!(page.pull_requests.len(), 1);
        assert_eq!(page.pull_requests[0].number, 3);
        assert_eq!(page.total_count, 3);
        assert!(page.has_next_page);
        assert_eq!(page.end_cursor.as_deref(), Some("next"));
    }

    #[test]
    fn rejects_null_search_connection_and_malformed_pull_request() {
        assert!(parse_response(br#"{"data":{"search":null}}"#).is_err());
        assert!(parse_response(br#"{"data":{"search":{"issueCount":1,"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[{"__typename":"PullRequest"}]}}}"#).is_err());
    }
}
