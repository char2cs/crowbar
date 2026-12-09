use std::collections::BTreeSet;
use std::sync::Arc;

use serde_json::json;
use tokio::sync::mpsc;

use crate::live::panel_loader::{ReloadTarget, changes_reload};
use crate::live::state::{Hub, State};

const FILES_KIND: &str = "files";
const FORGE_KIND: &str = "forge";

fn followed_in<'a>(
    state: &'a State,
    (host, scope): (&'a str, &'a str),
) -> impl Iterator<Item = &'a str> {
    let followed = state.panels.followed().into_iter();
    followed.filter(move |chat| scope_of(state, FILES_KIND, (host, chat)).as_deref() == Some(scope))
}

pub(crate) fn is_followed(
    state: &State,
    (host, scope): (&str, &str),
) -> bool {
    followed_in(state, (host, scope)).next().is_some()
}

pub(crate) fn wanted_scopes(
    state: &State,
    host: &str,
) -> BTreeSet<String> {
    let followed = state.panels.followed();
    let watched = state.watched_chats.iter().map(String::as_str);
    let files = watched
        .chain(followed.iter().copied())
        .filter_map(|chat| scope_of(state, FILES_KIND, (host, chat)));
    let forge = followed
        .iter()
        .filter_map(|chat| scope_of(state, FORGE_KIND, (host, chat)));
    files.chain(forge).collect()
}

pub(crate) fn is_files(scope: &str) -> bool {
    scope
        .split_once(':')
        .is_some_and(|(kind, _)| kind == FILES_KIND)
}

fn scope_of(
    state: &State,
    kind: &str,
    (host, chat): (&str, &str),
) -> Option<String> {
    let slot = state.hosts.iter().find(|slot| slot.spec.id == host)?;
    let workspace = &slot.store.chats.get(chat)?.workspace_id;
    Some(workspace)
        .filter(|workspace| !workspace.is_empty())
        .map(|workspace| format!("{kind}:{workspace}"))
}

pub(crate) fn listed_of(
    state: &State,
    (host, scope): (&str, &str),
    folders: &[String],
) -> Vec<ReloadTarget> {
    followed_in(state, (host, scope))
        .flat_map(|chat| listed_in(state, chat, folders))
        .collect()
}

fn listed_in(
    state: &State,
    chat: &str,
    folders: &[String],
) -> Vec<ReloadTarget> {
    let Some(panel) = state.panels.chat(chat) else {
        return Vec::new();
    };
    let client = state.client_of_chat(chat);
    folders
        .iter()
        .filter(|folder| panel.listings.contains_key(*folder))
        .map(|directory| ReloadTarget {
            client: client.clone(),
            chat: chat.to_owned(),
            directory: directory.clone(),
        })
        .collect()
}

pub(crate) async fn load_all(
    hub: &Hub,
    targets: Vec<ReloadTarget>,
) {
    for target in targets {
        target.load(hub).await;
    }
}

pub(crate) fn send(
    outgoing: &mpsc::UnboundedSender<String>,
    (op, scope): (&str, &str),
) {
    let request = json!({"op": op, "scope": scope}).to_string();
    if outgoing.send(request).is_err() {
        tracing::debug!(scope, "the stream closed before the request went out");
    }
}

fn pending(
    first: String,
    told: &mut mpsc::UnboundedReceiver<String>,
) -> BTreeSet<String> {
    let rest = std::iter::from_fn(|| told.try_recv().ok());
    std::iter::once(first).chain(rest).collect()
}

pub(crate) async fn reload_git_when_told(
    hub: Arc<Hub>,
    (host, mut told): (String, mpsc::UnboundedReceiver<String>),
) {
    while let Some(first) = told.recv().await {
        reload_each(&hub, (&host, pending(first, &mut told))).await;
    }
}

async fn reload_each(
    hub: &Hub,
    (host, workspaces): (&str, BTreeSet<String>),
) {
    for workspace in workspaces {
        changes_reload::reload(hub, (host, &workspace)).await;
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::live::Follower;
    use crate::live::HostSpec;
    use crate::test_support::{state, state_on};

    fn the_followed_chats_workspace_is_wanted_and_only_listed_folders_are_relisted() {
        let (mut state, _) = state();
        let followed = |state: &State| is_followed(state, ("local", "files:hw"));
        assert!(!followed(&state), "no chat followed");
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        state.watched_chats = ["bo".to_owned(), "gone".to_owned()].into();
        assert!(followed(&state));
        assert!(!is_followed(&state, ("local", "files:b")), "only watched");
        let wanted: Vec<String> = wanted_scopes(&state, "local").into_iter().collect();
        assert_eq!(
            wanted,
            ["files:b", "files:hw", "forge:hw"],
            "and each open chat's files, but only the followed chat's forge"
        );
        assert!(
            wanted_scopes(&state, "elsewhere").is_empty(),
            "another host's chats"
        );
        if let Some(panel) = state.panels.chat_mut("hc") {
            panel.list("src", Vec::new());
        }
        let folders = ["src".to_owned(), "lib".to_owned()];
        let elsewhere = listed_of(&state, ("local", "files:b"), &folders);
        assert!(elsewhere.is_empty(), "another workspace's change");
        let listed: Vec<String> = listed_of(&state, ("local", "files:hw"), &folders)
            .into_iter()
            .map(|target| target.directory)
            .collect();
        assert_eq!(listed, ["src"]);
    }

    fn a_remote_chats_scopes_are_wanted_only_on_its_own_host() {
        let (mut state, _) = state_on(HostSpec {
            id: "box".into(),
            name: "Box".into(),
            endpoint: Some("box:3737".into()),
        });
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        let wanted: Vec<String> = wanted_scopes(&state, "box").into_iter().collect();
        assert_eq!(wanted, ["files:hw", "forge:hw"]);
        assert_eq!(wanted_scopes(&state, "local"), BTreeSet::new());
    }

    fn every_followers_chat_is_wanted_and_a_released_ones_is_dropped() {
        let (mut state, _) = state();
        let window = state.panels.add();
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        state.panels.follow(window, Some("bo".into()));
        let wanted: Vec<String> = wanted_scopes(&state, "local").into_iter().collect();
        assert_eq!(wanted, ["files:b", "files:hw", "forge:b", "forge:hw"]);
        assert!(is_followed(&state, ("local", "files:b")));
        state.panels.release(window);
        let wanted: Vec<String> = wanted_scopes(&state, "local").into_iter().collect();
        assert_eq!(wanted, ["files:hw", "forge:hw"]);
    }

    const CASES: [fn(); 3] = [
        the_followed_chats_workspace_is_wanted_and_only_listed_folders_are_relisted,
        a_remote_chats_scopes_are_wanted_only_on_its_own_host,
        every_followers_chat_is_wanted_and_a_released_ones_is_dropped,
    ];

    #[test]
    fn the_wanted_scopes_follow_every_followed_chat() {
        for case in CASES {
            case();
        }
    }
}
