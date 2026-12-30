use std::collections::BTreeSet;

use daemonapi::{Frame, IdeOwner};
use serde_json::json;
use tokio::sync::mpsc;

use crate::model::live::OPERATIONS_SCOPE;
use crate::model::live::panel_loader::ReloadTarget;
use crate::model::live::state::{Hub, State};

const FILES_KIND: &str = "files";
const SPACE_KIND: &str = "space";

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
    let owner = IdeOwner::parse(chat);
    let held = slot.holds(&owner);
    held.then(|| format!("{kind}:{}", owner.id()))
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
    use crate::model::live::Follower;
    use crate::model::live::HostSpec;
    use crate::test_support::{seed_row, state, state_on};

    fn the_followed_chats_thread_is_wanted_and_only_listed_folders_are_relisted() {
        let (mut state, _) = state();
        let followed = |state: &State| is_followed(state, ("local", "files:hc"));
        assert!(!followed(&state), "no chat followed");
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        state.watched_chats = ["bo".to_owned(), "gone".to_owned()].into();
        assert!(followed(&state));
        assert!(!is_followed(&state, ("local", "files:bo")), "only watched");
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
        if let Some(panel) = state.panels.chat_mut("hc") {
            panel.list("src", Vec::new());
        }
        let folders = ["src".to_owned(), "lib".to_owned()];
        let elsewhere = listed_of(&state, ("local", "files:bo"), &folders);
        assert!(elsewhere.is_empty(), "another thread's change");
        let listed: Vec<String> = listed_of(&state, ("local", "files:hc"), &folders)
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
        assert_eq!(wanted, ["files:hc", "operations", "space:p"]);
        assert_eq!(
            wanted_scopes(&state, "local"),
            BTreeSet::from(["operations".to_owned()])
        );
    }

    fn every_followers_chat_is_wanted_and_a_released_ones_is_dropped() {
        let (mut state, _) = state();
        let window = state.panels.add();
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        state.panels.follow(window, Some("bo".into()));
        let wanted: Vec<String> = wanted_scopes(&state, "local").into_iter().collect();
        assert_eq!(wanted, ["files:bo", "files:hc", "operations", "space:p"]);
        assert!(is_followed(&state, ("local", "files:bo")));
        state.panels.release(window);
        let wanted: Vec<String> = wanted_scopes(&state, "local").into_iter().collect();
        assert_eq!(wanted, ["files:hc", "operations", "space:p"]);
    }

    fn a_followed_or_open_row_wants_the_changes_of_its_own_files() {
        let (mut state, _) = state();
        seed_row(&mut state, ("r", ""));
        seed_row(&mut state, ("open", ""));
        state.panels.follow(Follower::MAIN, Some("row:p:r".into()));
        state.watched_chats = ["row:p:open".to_owned()].into();
        let wanted: Vec<String> = wanted_scopes(&state, "local").into_iter().collect();
        assert_eq!(wanted, ["files:open", "files:r", "operations", "space:p"]);
        assert!(is_followed(&state, ("local", "files:r")));
        if let Some(panel) = state.panels.chat_mut("row:p:r") {
            panel.list("src", Vec::new());
        }
        let listed: Vec<String> = listed_of(&state, ("local", "files:r"), &["src".to_owned()])
            .into_iter()
            .map(|target| target.chat)
            .collect();
        assert_eq!(listed, ["row:p:r"]);
    }

    const CASES: [fn(); 4] = [
        a_followed_or_open_row_wants_the_changes_of_its_own_files,
        the_followed_chats_thread_is_wanted_and_only_listed_folders_are_relisted,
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
