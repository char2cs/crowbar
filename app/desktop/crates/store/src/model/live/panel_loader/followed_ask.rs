use std::sync::Arc;

use tokio::runtime::Handle;

use crate::model::live::OutcomeSink;
use crate::model::live::panel_loader::load_reported;
use crate::model::live::state::lookup::folder_setup::{self, FolderSetup};
use crate::model::live::state::{Hub, State};

type Asked = (String, daemonapi::Client, Vec<String>);

fn begin(state: &mut State) -> Option<Asked> {
    let chat = state.panels.chat.clone()?;
    let client = state.client_of_chat(&chat)?;
    if !folder_is_there(state, &chat) {
        return None;
    }
    state.panels.ask()?;
    let open =
        state
            .panels
            .expansions
            .paths(crate::model::sidebar::reads::file::files::followed_thread(
                state,
            ));
    Some((chat, client, open))
}

fn folder_is_there(
    state: &mut State,
    chat: &str,
) -> bool {
    let held = state
        .hosts
        .iter()
        .find(|slot| slot.store.threads.get(chat).is_some());
    let Some(setup) = held.map(|slot| folder_setup::of(&slot.store, chat)) else {
        return false;
    };
    match setup {
        FolderSetup::SettingUp => state.panels.wait_for_folder(),
        FolderSetup::Failed => state.panels.stop_waiting(),
        FolderSetup::There => return true,
    }
    false
}

pub(crate) fn ask(
    hub: &Arc<Hub>,
    (handle, outcome): (&Handle, &OutcomeSink),
) {
    let Some(asked) = hub.edit_view(begin) else {
        return;
    };
    let (hub, outcome) = (Arc::clone(hub), Arc::clone(outcome));
    handle.spawn(async move { load_all(&hub, &outcome, asked).await });
}

async fn load_all(
    hub: &Hub,
    outcome: &OutcomeSink,
    asked: Asked,
) {
    let (chat, client, open) = asked;
    load_reported(hub, (&client, outcome), (&chat, "")).await;
    for directory in &open {
        load_reported(hub, (&client, outcome), (&chat, directory)).await;
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::model::live::held::ThreadState;
    use crate::test_support::state;

    fn thread_is(
        state: &mut State,
        said: ThreadState,
    ) {
        let threads = &mut state.hosts[0].store.threads;
        threads.alter("hc", |thread| thread.state = Some(said));
    }

    fn folder_is(
        state: &mut State,
        kind: &str,
    ) {
        let folder = json!({"id": "w", "forThread": "hc", "state": {"kind": kind}});
        let folder = serde_json::from_value(folder).unwrap();
        state.hosts[0].store.folders.put("w", 99, folder);
    }

    type Setting = (&'static str, fn(&mut State), bool);

    const NOT_THERE: [Setting; 3] = [
        (
            "pending",
            |state| thread_is(state, ThreadState::Pending),
            true,
        ),
        ("busy folder", |state| folder_is(state, "busy"), true),
        (
            "failed",
            |state| thread_is(state, ThreadState::Failed),
            false,
        ),
    ];

    fn a_thread_without_its_folder_is_not_asked_for_and_is_once_it_has_one() {
        for (name, setting, loading) in NOT_THERE {
            let (mut state, _) = state();
            state.panels.follow(Some("hc".into()));
            setting(&mut state);
            assert!(begin(&mut state).is_none(), "{name}");
            assert_eq!(state.panels.listing_root(), loading, "{name}");
            thread_is(&mut state, ThreadState::Ready);
            folder_is(&mut state, "ready");
            assert!(begin(&mut state).is_some(), "{name}");
            assert!(begin(&mut state).is_none(), "{name}: asked already");
        }
    }

    fn a_setup_that_fails_stops_the_wait_for_the_folder() {
        let (mut state, _) = state();
        state.panels.follow(Some("hc".into()));
        thread_is(&mut state, ThreadState::Pending);
        assert!(begin(&mut state).is_none());
        let waiting = state.panels.version();
        thread_is(&mut state, ThreadState::Failed);
        assert!(begin(&mut state).is_none());
        assert!(!state.panels.listing_root());
        assert_ne!(state.panels.version(), waiting);
    }

    fn a_followed_chat_is_asked_for_once_its_host_knows_it_and_only_once() {
        let (mut state, _) = state();
        state.panels.follow(Some("unknown".into()));
        assert!(begin(&mut state).is_none(), "no host knows the chat yet");
        state.panels.follow(Some("hc".into()));
        let asked = begin(&mut state).map(|(chat, ..)| chat);
        assert_eq!(asked.as_deref(), Some("hc"));
        assert!(begin(&mut state).is_none(), "asked already");
    }

    const CASES: [fn(); 3] = [
        a_followed_chat_is_asked_for_once_its_host_knows_it_and_only_once,
        a_thread_without_its_folder_is_not_asked_for_and_is_once_it_has_one,
        a_setup_that_fails_stops_the_wait_for_the_folder,
    ];

    #[test]
    fn the_tree_is_asked_for_once_the_followed_thread_has_its_folder() {
        for case in CASES {
            case();
        }
    }
}
