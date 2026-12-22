use std::collections::BTreeSet;

use daemonapi::Frame;
use serde_json::json;
use tokio::sync::mpsc;

use crate::model::live::OPERATIONS_SCOPE;
use crate::model::live::panel_loader::ReloadTarget;
use crate::model::live::state::{Hub, State};

const FILES_KIND: &str = "files";
const SPACE_KIND: &str = "space";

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
    let operations = OPERATIONS_SCOPE.to_owned();
    files
        .chain(space_scopes(state, host))
        .chain(std::iter::once(operations))
        .collect()
}

fn space_scopes(
    state: &State,
    host: &str,
) -> Vec<String> {
    let slot = state.hosts.iter().find(|slot| slot.spec.id == host);
    slot.into_iter()
        .flat_map(|slot| slot.store.spaces.values())
        .map(|space| format!("{SPACE_KIND}:{}", space.id))
        .collect()
}

pub(crate) fn resubscribe(
    (hub, host): (&Hub, &str),
    frame: &Frame,
    outgoing: &mpsc::UnboundedSender<String>,
) {
    let Frame::Closed { scope, .. } = frame else {
        return;
    };
    if is_kind(scope, SPACE_KIND) || scope == OPERATIONS_SCOPE {
        hub.apply(host, frame.clone());
    }
    send(outgoing, ("sub", scope));
}

pub(crate) fn space_of(scope: &str) -> Option<&str> {
    is_kind(scope, SPACE_KIND)
        .then(|| scope.split_once(':'))
        .flatten()
        .map(|(_, space)| space)
}

pub(crate) fn is_files(scope: &str) -> bool {
    is_kind(scope, FILES_KIND)
}

fn is_kind(
    scope: &str,
    wanted: &str,
) -> bool {
    scope
        .split_once(':')
        .is_some_and(|(kind, _)| kind == wanted)
}

fn scope_of(
    state: &State,
    kind: &str,
    (host, chat): (&str, &str),
) -> Option<String> {
    let slot = state.hosts.iter().find(|slot| slot.spec.id == host)?;
    slot.store.threads.get(chat)?;
    Some(format!("{kind}:{chat}"))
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

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::HostSpec;
    use crate::test_support::{state, state_on};

    #[test]
    fn the_followed_chats_thread_is_wanted_and_only_listed_folders_are_relisted() {
        let (mut state, _) = state();
        assert_eq!(followed_scope(&state, "local"), None, "no chat followed");
        state.panels.follow(Some("hc".into()));
        state.watched_chats = ["bo".to_owned(), "gone".to_owned()].into();
        assert_eq!(followed_scope(&state, "local").as_deref(), Some("files:hc"));
        let wanted: Vec<String> = wanted_scopes(&state, "local").into_iter().collect();
        assert_eq!(
            wanted,
            ["files:bo", "files:hc", "operations", "space:p"],
            "each open chat's files, the operations and each space's tree"
        );
        assert_eq!(
            wanted_scopes(&state, "elsewhere").len(),
            1,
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
        assert_eq!(wanted, ["files:hc", "operations", "space:p"]);
        assert_eq!(
            wanted_scopes(&state, "local"),
            BTreeSet::from(["operations".to_owned()])
        );
    }
}
