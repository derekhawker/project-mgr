use crate::change_review::ReviewLayer;
use crate::management::ManagementStore;
use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;
use std::time::{SystemTime, UNIX_EPOCH};

const MIN_NAVIGATOR_WIDTH: u32 = 120;
const MAX_NAVIGATOR_WIDTH: u32 = 600;

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct PresentationPreferences {
    pub shared: SharedPreferences,
    pub change_review: ChangeReviewPreferences,
    pub ports: PortPreferences,
    pub pull_requests: PullRequestPreferences,
    #[serde(flatten)]
    pub other: BTreeMap<String, serde_json::Value>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct PullRequestPreferences {
    pub state: String,
    pub author: String,
    pub draft: String,
    pub sort: String,
    #[serde(flatten)]
    pub other: BTreeMap<String, serde_json::Value>,
}

impl Default for PullRequestPreferences {
    fn default() -> Self {
        Self {
            state: "open".into(),
            author: String::new(),
            draft: "ready".into(),
            sort: "recentlyUpdated".into(),
            other: BTreeMap::new(),
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct PortPreferences {
    pub selection: String,
    #[serde(flatten)]
    pub other: BTreeMap<String, serde_json::Value>,
}

impl Default for PortPreferences {
    fn default() -> Self {
        Self {
            selection:
                "3000-3010,4200,4321,5000-5010,5173-5180,5432,6379,8000-8010,8080-8090,9229,27017"
                    .into(),
            other: BTreeMap::new(),
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum ChangeReviewMode {
    #[default]
    Unified,
    Split,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct ChangeReviewPreferences {
    pub mode: ChangeReviewMode,
    pub visible_layers: Vec<ReviewLayer>,
    #[serde(flatten)]
    pub other: BTreeMap<String, serde_json::Value>,
}

impl Default for ChangeReviewPreferences {
    fn default() -> Self {
        Self {
            mode: ChangeReviewMode::default(),
            visible_layers: Vec::new(),
            other: BTreeMap::new(),
        }
    }
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct SharedPreferences {
    pub file_navigator: FileNavigatorPreferences,
    #[serde(flatten)]
    pub other: BTreeMap<String, serde_json::Value>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub struct FileNavigatorPreferences {
    pub width: u32,
    #[serde(flatten)]
    pub other: BTreeMap<String, serde_json::Value>,
}

impl Default for FileNavigatorPreferences {
    fn default() -> Self {
        Self {
            width: 285,
            other: BTreeMap::new(),
        }
    }
}

impl Default for PresentationPreferences {
    fn default() -> Self {
        Self {
            shared: SharedPreferences::default(),
            change_review: ChangeReviewPreferences::default(),
            ports: PortPreferences::default(),
            pull_requests: PullRequestPreferences::default(),
            other: BTreeMap::new(),
        }
    }
}

pub fn set_pull_request_filters(
    store: &ManagementStore,
    state: String,
    author: String,
    draft: String,
    sort: String,
) -> Result<PresentationPreferences, String> {
    for (name, value, allowed) in [
        (
            "state",
            state.as_str(),
            &["open", "closed", "merged", "all"][..],
        ),
        ("draft", draft.as_str(), &["all", "draft", "ready"][..]),
        (
            "sort",
            sort.as_str(),
            &[
                "recentlyUpdated",
                "leastRecentlyUpdated",
                "newest",
                "oldest",
            ][..],
        ),
    ] {
        if !allowed.contains(&value) {
            return Err(format!("Invalid pull request {name} filter."));
        }
    }
    // Accept GitHub's app-account login suffix, but no search query syntax.
    let login = author.strip_suffix("[bot]").unwrap_or(&author);
    if !author.is_empty()
        && (author.len() > 100
            || login.is_empty()
            || !login
                .bytes()
                .all(|b| b.is_ascii_alphanumeric() || b == b'-' || b == b'_'))
    {
        return Err("Invalid pull request author filter.".into());
    }
    update(store, |preferences| {
        preferences.pull_requests.state = state;
        preferences.pull_requests.author = author;
        preferences.pull_requests.draft = draft;
        preferences.pull_requests.sort = sort;
    })
}

pub fn set_port_selection(
    store: &ManagementStore,
    selection: String,
) -> Result<PresentationPreferences, String> {
    let trimmed = selection.trim();
    if trimmed.len() > 2048 {
        return Err("Port selection is too long.".into());
    }
    if !trimmed.is_empty() {
        for token in trimmed.split(',').map(str::trim) {
            let parts: Vec<_> = token.split('-').collect();
            if parts.len() > 2 {
                return Err(format!("Invalid port range: {token}"));
            }
            let start = parts[0]
                .parse::<u16>()
                .map_err(|_| format!("Invalid port: {token}"))?;
            let end = if parts.len() == 2 {
                parts[1]
                    .parse::<u16>()
                    .map_err(|_| format!("Invalid port range: {token}"))?
            } else {
                start
            };
            if start == 0 || end < start {
                return Err(format!("Invalid port range: {token}"));
            }
        }
    }
    update(store, |preferences| {
        preferences.ports.selection = trimmed.to_owned()
    })
}

pub fn load(store: &ManagementStore) -> Result<PresentationPreferences, String> {
    let value = store
        .get_setting("presentation_preferences")
        .map_err(|e| e.to_string())?
        .map(|setting| setting.value);
    parse(value.as_deref())
}

fn parse(value: Option<&str>) -> Result<PresentationPreferences, String> {
    let mut preferences: PresentationPreferences = match value {
        Some(value) => serde_json::from_str(value).map_err(|e| e.to_string()),
        None => Ok(PresentationPreferences::default()),
    }?;
    preferences.shared.file_navigator.width = preferences
        .shared
        .file_navigator
        .width
        .clamp(MIN_NAVIGATOR_WIDTH, MAX_NAVIGATOR_WIDTH);
    Ok(preferences)
}

pub fn set_navigator_width(
    store: &ManagementStore,
    width: u32,
) -> Result<PresentationPreferences, String> {
    if !(MIN_NAVIGATOR_WIDTH..=MAX_NAVIGATOR_WIDTH).contains(&width) {
        return Err("Navigator width must be between 120 and 600 pixels.".into());
    }
    update(store, |preferences| {
        preferences.shared.file_navigator.width = width
    })
}

pub fn set_change_review_mode(
    store: &ManagementStore,
    mode: ChangeReviewMode,
) -> Result<PresentationPreferences, String> {
    update(store, |preferences| preferences.change_review.mode = mode)
}

fn update(
    store: &ManagementStore,
    change: impl FnOnce(&mut PresentationPreferences),
) -> Result<PresentationPreferences, String> {
    let now = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map_err(|e| e.to_string())?
        .as_millis() as i64;
    store.update_presentation_preferences(
        |value| {
            let mut preferences = parse(value.as_deref())?;
            change(&mut preferences);
            let value = serde_json::to_string(&preferences).map_err(|e| e.to_string())?;
            Ok((value, preferences))
        },
        now,
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn concurrent_setters_on_separate_connections_preserve_all_fields() {
        use std::sync::{Arc, Barrier};
        let fixture = tempfile::tempdir().unwrap();
        let home = fixture.path().join("home");
        std::fs::create_dir_all(&home).unwrap();
        let database = fixture.path().join("settings.sqlite");
        let stores: Vec<_> = (0..4)
            .map(|_| ManagementStore::open_with_paths(&database, &home, fixture.path()).unwrap())
            .collect();
        let barrier = Arc::new(Barrier::new(4));
        std::thread::scope(|scope| {
            for (index, store) in stores.iter().enumerate() {
                let barrier = Arc::clone(&barrier);
                scope.spawn(move || {
                    for _ in 0..20 {
                        barrier.wait();
                        match index {
                            0 => {
                                set_navigator_width(store, 420).unwrap();
                            }
                            1 => {
                                set_change_review_mode(store, ChangeReviewMode::Split).unwrap();
                            }
                            2 => {
                                set_port_selection(store, "5173".into()).unwrap();
                            }
                            _ => {
                                set_pull_request_filters(
                                    store,
                                    "closed".into(),
                                    "octocat".into(),
                                    "draft".into(),
                                    "oldest".into(),
                                )
                                .unwrap();
                            }
                        }
                    }
                });
            }
        });
        let prefs = load(&stores[0]).unwrap();
        assert_eq!(prefs.shared.file_navigator.width, 420);
        assert_eq!(prefs.change_review.mode, ChangeReviewMode::Split);
        assert_eq!(prefs.ports.selection, "5173");
        assert_eq!(
            (
                &*prefs.pull_requests.state,
                &*prefs.pull_requests.author,
                &*prefs.pull_requests.draft,
                &*prefs.pull_requests.sort
            ),
            ("closed", "octocat", "draft", "oldest")
        );
    }

    #[test]
    fn transaction_waits_for_other_connection_before_reading() {
        use std::sync::mpsc;
        use std::time::Duration;
        let fixture = tempfile::tempdir().unwrap();
        let home = fixture.path().join("home");
        std::fs::create_dir_all(&home).unwrap();
        let database = fixture.path().join("settings.sqlite");
        let first = ManagementStore::open_with_paths(&database, &home, fixture.path()).unwrap();
        let second = ManagementStore::open_with_paths(&database, &home, fixture.path()).unwrap();
        let (entered_tx, entered_rx) = mpsc::channel();
        let (release_tx, release_rx) = mpsc::channel();
        let (read_tx, read_rx) = mpsc::channel();
        std::thread::scope(|scope| {
            scope.spawn(move || {
                first
                    .update_presentation_preferences(
                        |_| {
                            entered_tx.send(()).unwrap();
                            release_rx.recv().unwrap();
                            Ok((r#"{"ports":{"selection":"5173"}}"#.into(), ()))
                        },
                        1,
                    )
                    .unwrap()
            });
            entered_rx.recv().unwrap();
            scope.spawn(move || {
                second
                    .update_presentation_preferences(
                        |value| {
                            read_tx.send(value.clone()).unwrap();
                            Ok((value.unwrap(), ()))
                        },
                        2,
                    )
                    .unwrap()
            });
            assert!(read_rx.recv_timeout(Duration::from_millis(100)).is_err());
            release_tx.send(()).unwrap();
            assert!(read_rx
                .recv_timeout(Duration::from_secs(3))
                .unwrap()
                .unwrap()
                .contains("5173"));
        });
    }

    #[test]
    fn pull_request_filters_default_for_old_and_partial_records() {
        let store = ManagementStore::in_memory().unwrap();
        store
            .set_setting(
                "presentation_preferences",
                r#"{"shared":{"fileNavigator":{"width":300}},"pullRequests":{"state":"closed"}}"#,
                1,
            )
            .unwrap();
        let prefs = load(&store).unwrap();
        assert_eq!(prefs.pull_requests.state, "closed");
        assert_eq!(prefs.pull_requests.author, "");
        assert_eq!(prefs.pull_requests.draft, "ready");
        assert_eq!(prefs.pull_requests.sort, "recentlyUpdated");
        assert_eq!(prefs.shared.file_navigator.width, 300);
        store
            .set_setting("presentation_preferences", "{}", 2)
            .unwrap();
        assert_eq!(load(&store).unwrap().pull_requests.state, "open");
    }

    #[test]
    fn pull_request_filters_persist_validate_and_preserve_other_preferences() {
        let store = ManagementStore::in_memory().unwrap();
        store
            .set_setting(
                "presentation_preferences",
                r#"{"extra":true,"pullRequests":{"future":42}}"#,
                1,
            )
            .unwrap();
        set_pull_request_filters(
            &store,
            "merged".into(),
            "dependabot[bot]".into(),
            "draft".into(),
            "oldest".into(),
        )
        .unwrap();
        for (state, author, draft, sort) in [
            ("invalid", "octocat", "draft", "oldest"),
            ("merged", "octocat is:open", "draft", "oldest"),
            ("merged", "[bot]", "draft", "oldest"),
            ("merged", "octocat[bot][bot]", "draft", "oldest"),
            ("merged", "octocat", "invalid", "oldest"),
            ("merged", "octocat", "draft", "invalid"),
        ] {
            assert!(set_pull_request_filters(
                &store,
                state.into(),
                author.into(),
                draft.into(),
                sort.into()
            )
            .is_err());
        }
        set_navigator_width(&store, 320).unwrap();
        let prefs = load(&store).unwrap();
        assert_eq!(
            (
                &*prefs.pull_requests.state,
                &*prefs.pull_requests.author,
                &*prefs.pull_requests.draft,
                &*prefs.pull_requests.sort
            ),
            ("merged", "dependabot[bot]", "draft", "oldest")
        );
        assert_eq!(prefs.pull_requests.other["future"], 42);
        assert_eq!(prefs.other["extra"], true);
    }

    #[test]
    fn pull_request_filters_accept_all_supported_values() {
        let store = ManagementStore::in_memory().unwrap();
        for state in ["open", "closed", "merged", "all"] {
            for draft in ["all", "draft", "ready"] {
                for sort in [
                    "recentlyUpdated",
                    "leastRecentlyUpdated",
                    "newest",
                    "oldest",
                ] {
                    for author in ["", "octocat", "dependabot[bot]"] {
                        set_pull_request_filters(
                            &store,
                            state.into(),
                            author.into(),
                            draft.into(),
                            sort.into(),
                        )
                        .unwrap();
                    }
                }
            }
        }
        assert!(set_pull_request_filters(
            &store,
            "open".into(),
            "a".repeat(101),
            "ready".into(),
            "newest".into()
        )
        .is_err());
    }

    #[test]
    fn port_selection_defaults_persists_and_rejects_invalid_ranges_without_overwriting() {
        let store = ManagementStore::in_memory().unwrap();
        let default = load(&store).unwrap();
        assert_eq!(
            default.ports.selection,
            PortPreferences::default().selection
        );
        set_port_selection(&store, "3001-3003,5173".into()).unwrap();
        assert_eq!(load(&store).unwrap().ports.selection, "3001-3003,5173");
        assert!(set_port_selection(&store, "3005-3001".into()).is_err());
        assert_eq!(load(&store).unwrap().ports.selection, "3001-3003,5173");
    }

    #[test]
    fn old_preference_records_load_with_default_port_selection() {
        let store = ManagementStore::in_memory().unwrap();
        store
            .set_setting(
                "presentation_preferences",
                r#"{"shared":{"fileNavigator":{"width":300}},"changeReview":{"mode":"unified"}}"#,
                1,
            )
            .unwrap();
        assert_eq!(
            load(&store).unwrap().ports.selection,
            PortPreferences::default().selection
        );
    }

    #[test]
    fn persisted_navigator_width_is_limited_to_the_current_maximum() {
        let store = ManagementStore::in_memory().unwrap();
        store
            .set_setting(
                "presentation_preferences",
                r#"{"shared":{"fileNavigator":{"width":640}}}"#,
                1,
            )
            .unwrap();
        assert_eq!(load(&store).unwrap().shared.file_navigator.width, 600);
    }

    #[test]
    fn existing_review_layer_selection_survives_other_preference_updates() {
        let store = ManagementStore::in_memory().unwrap();
        assert!(load(&store)
            .unwrap()
            .change_review
            .visible_layers
            .is_empty());
        store
            .set_setting(
                "presentation_preferences",
                r#"{"changeReview":{"mode":"unified","visibleLayers":["tests","docs"]}}"#,
                1,
            )
            .unwrap();
        set_navigator_width(&store, 300).unwrap();
        assert_eq!(
            load(&store).unwrap().change_review.visible_layers,
            vec![ReviewLayer::Tests, ReviewLayer::Docs]
        );
    }

    #[test]
    fn old_change_review_preferences_default_to_no_saved_layer_selection() {
        let store = ManagementStore::in_memory().unwrap();
        store
            .set_setting(
                "presentation_preferences",
                r#"{"changeReview":{"mode":"unified"}}"#,
                1,
            )
            .unwrap();
        assert!(load(&store)
            .unwrap()
            .change_review
            .visible_layers
            .is_empty());
    }
}
