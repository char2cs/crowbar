use std::collections::BTreeSet;
use std::sync::Arc;

use serde_json::json;
use tokio::sync::{Notify, mpsc};

use crate::live::panel_loader::{ReloadTarget, changes_reload};
use crate::live::state::{Hub, State};

const FILES_KIND: &str = "files";
const FORGE_KIND: &str = "forge";

pub(crate) fn followed_scope(
    state: &State,
    host: &str,
) -> Option<String> {
    scope_of(state, FILES_KIND, (host, state.panels.chat.as_deref()?))
}

pub(crate) fn wanted_scopes(
    state: &State,
    host: &str,
) -> BTreeSet<String> {
    let focused = state.panels.chat.as_deref();
    let watched = state.watched_chats.iter().map(String::as_str);
    let files = watched
        .chain(focused)
        .filter_map(|chat| scope_of(state, FILES_KIND, (host, chat)));
    let forge = focused.and_then(|chat| scope_of(state, FORGE_KIND, (host, chat)));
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
    folders: Vec<String>,
) -> Vec<ReloadTarget> {
    let Some(chat) = state.panels.chat.clone() else {
        return Vec::new();
    };
    let client = state.client_of_chat(&chat);
    folders
        .into_iter()
        .filter(|folder| state.panels.listings.contains_key(folder))
        .map(|directory| ReloadTarget {
            client: client.clone(),
            chat: chat.clone(),
            directory,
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

pub(crate) async fn reload_git_when_told(
    hub: Arc<Hub>,
    told: Arc<Notify>,
) {
    loop {
        told.notified().await;
        changes_reload::reload(&hub).await;
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::live::HostSpec;
    use crate::test_support::{state, state_on};

    #[test]
    fn the_followed_chats_workspace_is_wanted_and_only_listed_folders_are_relisted() {
        let (mut state, _) = state();
        assert_eq!(followed_scope(&state, "local"), None, "no chat followed");
        state.panels.follow(Some("hc".into()));
        state.watched_chats = ["bo".to_owned(), "gone".to_owned()].into();
        assert_eq!(followed_scope(&state, "local").as_deref(), Some("files:hw"));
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
        state.panels.list("hc", "src", Vec::new());
        let folders = vec!["src".to_owned(), "lib".to_owned()];
        let listed: Vec<String> = listed_of(&state, folders)
            .into_iter()
            .map(|target| target.directory)
            .collect();
        assert_eq!(listed, ["src"]);
    }

    #[test]
    fn a_remote_chats_scopes_are_wanted_only_on_its_own_host() {
        let (mut state, _) = state_on(HostSpec {
            id: "box".into(),
            name: "Box".into(),
            endpoint: Some("box:3737".into()),
        });
        state.panels.follow(Some("hc".into()));
        let wanted: Vec<String> = wanted_scopes(&state, "box").into_iter().collect();
        assert_eq!(wanted, ["files:hw", "forge:hw"]);
        assert_eq!(wanted_scopes(&state, "local"), BTreeSet::new());
    }
}
