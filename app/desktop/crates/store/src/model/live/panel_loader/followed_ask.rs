use std::sync::Arc;

use tokio::runtime::Handle;

use crate::model::live::ChatPanel;
use crate::model::live::OutcomeSink;
use crate::model::live::held::Follower;
use crate::model::live::panel_loader::asked::Asked;
use crate::model::live::panel_loader::load_reported;
use crate::model::live::state::lookup::folder_setup::{self, FolderSetup};
use crate::model::live::state::{Hub, State};
use crate::model::sidebar::reads::file::files;

fn begin(
    state: &mut State,
    follower: Follower,
) -> Option<Asked> {
    let chat = state.panels.chat_of(follower)?.to_owned();
    let client = state.client_of_chat(&chat)?;
    if !folder_is_there(state, &chat) {
        return None;
    }
    let expanded = state
        .panels
        .following(follower)?
        .expansions
        .paths(files::followed_thread(state, follower));
    let panel = state.panels.chat_mut(&chat)?;
    let first = panel.ask();
    let open: Vec<String> = expanded
        .into_iter()
        .filter(|directory| !panel.listings.contains_key(directory))
        .collect();
    (first || !open.is_empty()).then_some(Asked {
        chat,
        client,
        first,
        open,
    })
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
    let mark: fn(&mut ChatPanel) = match setup {
        FolderSetup::There => return true,
        FolderSetup::SettingUp => ChatPanel::wait_for_folder,
        FolderSetup::Failed => ChatPanel::stop_waiting,
    };
    if let Some(panel) = state.panels.chat_mut(chat) {
        mark(panel);
    }
    false
}

fn unasked(
    state: &State,
    follower: Follower,
) -> bool {
    let chat = state.panels.chat_of(follower);
    let panel = chat.and_then(|chat| state.panels.chat(chat));
    panel.is_some_and(|panel| !panel.asked())
}

fn unanswered(state: &State) -> Vec<Follower> {
    let followers = state.panels.followers().into_iter();
    followers
        .filter(|follower| unasked(state, *follower))
        .collect()
}

fn begin_unasked(state: &mut State) -> Vec<Asked> {
    unanswered(state)
        .into_iter()
        .filter_map(|follower| begin(state, follower))
        .collect()
}

pub(crate) fn ask(
    hub: &Arc<Hub>,
    (handle, outcome): (&Handle, &OutcomeSink),
) {
    if hub.read(|state| unanswered(state).is_empty()) {
        return;
    }
    for asked in hub.edit_view(begin_unasked) {
        spawn_load(hub, (handle, outcome), asked);
    }
}

pub(crate) fn ask_for(
    hub: &Arc<Hub>,
    follower: Follower,
    (handle, outcome): (&Handle, &OutcomeSink),
) {
    if let Some(asked) = hub.edit_view(|state| begin(state, follower)) {
        spawn_load(hub, (handle, outcome), asked);
    }
}

fn spawn_load(
    hub: &Arc<Hub>,
    (handle, outcome): (&Handle, &OutcomeSink),
    asked: Asked,
) {
    let (hub, outcome) = (Arc::clone(hub), Arc::clone(outcome));
    handle.spawn(async move { load_all(&hub, &outcome, asked).await });
}

async fn load_all(
    hub: &Hub,
    outcome: &OutcomeSink,
    asked: Asked,
) {
    let Asked {
        chat,
        client,
        first,
        open,
    } = asked;
    if first {
        load_reported(hub, (&client, outcome), (&chat, "")).await;
    }
    for directory in &open {
        load_reported(hub, (&client, outcome), (&chat, directory)).await;
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;
    use sidebar::FolderPhase;

    use super::*;
    use crate::model::live::held::ThreadState;
    use crate::test_support::state;

    const MAIN: Follower = Follower::MAIN;

    fn panel(state: &State) -> ChatPanel {
        crate::test_support::main_panel(state)
    }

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
        ("failed", never_made, false),
    ];

    fn never_made(state: &mut State) {
        thread_is(state, ThreadState::Failed);
        folder_is(state, "failed");
    }

    fn a_failed_thread_whose_folder_is_there_is_listed_like_any_other() {
        for folder in ["ready", ""] {
            let (mut state, _) = state();
            state.panels.follow(MAIN, Some("hc".into()));
            thread_is(&mut state, ThreadState::Failed);
            made(&mut state, folder);
            assert!(begin(&mut state, MAIN).is_some(), "folder {folder:?}");
        }
    }

    fn made(
        state: &mut State,
        kind: &str,
    ) {
        if kind.is_empty() {
            return;
        }
        folder_is(state, kind);
    }

    fn a_folder_never_made_is_said_to_be_gone_and_a_retry_lists_it() {
        let (mut state, _) = state();
        state.panels.follow(MAIN, Some("hc".into()));
        never_made(&mut state);
        assert!(begin(&mut state, MAIN).is_none());
        assert_eq!(files::phase(&state, MAIN), FolderPhase::Unreadable);
        thread_is(&mut state, ThreadState::Pending);
        folder_is(&mut state, "busy");
        assert!(begin(&mut state, MAIN).is_none());
        assert_eq!(files::phase(&state, MAIN), FolderPhase::Loading);
        thread_is(&mut state, ThreadState::Ready);
        folder_is(&mut state, "ready");
        assert!(begin(&mut state, MAIN).is_some(), "by itself");
    }

    fn a_thread_without_its_folder_is_not_asked_for_and_is_once_it_has_one() {
        for (name, setting, loading) in NOT_THERE {
            let (mut state, _) = state();
            state.panels.follow(MAIN, Some("hc".into()));
            setting(&mut state);
            assert!(begin(&mut state, MAIN).is_none(), "{name}");
            assert_eq!(panel(&state).listing_root(), loading, "{name}");
            thread_is(&mut state, ThreadState::Ready);
            folder_is(&mut state, "ready");
            assert!(begin(&mut state, MAIN).is_some(), "{name}");
            assert!(begin(&mut state, MAIN).is_none(), "{name}: asked already");
        }
    }

    fn a_setup_that_fails_stops_the_wait_for_the_folder() {
        let (mut state, _) = state();
        state.panels.follow(MAIN, Some("hc".into()));
        thread_is(&mut state, ThreadState::Pending);
        assert!(begin(&mut state, MAIN).is_none());
        let waiting = panel(&state).version();
        never_made(&mut state);
        assert!(begin(&mut state, MAIN).is_none());
        assert!(!panel(&state).listing_root());
        assert_ne!(panel(&state).version(), waiting);
    }

    type Seen = (String, bool, Vec<String>);

    fn asked(
        state: &mut State,
        follower: Follower,
    ) -> Option<Seen> {
        begin(state, follower).map(|asked| (asked.chat, asked.first, asked.open))
    }

    fn a_followed_chat_is_asked_for_once_its_host_knows_it_and_only_once() {
        let (mut state, _) = state();
        state.panels.follow(MAIN, Some("unknown".into()));
        assert!(
            begin(&mut state, MAIN).is_none(),
            "no host knows the chat yet"
        );
        state.panels.follow(MAIN, Some("hc".into()));
        let first = asked(&mut state, MAIN);
        assert_eq!(first, Some(("hc".into(), true, Vec::new())));
        assert!(begin(&mut state, MAIN).is_none(), "asked already");
    }

    fn a_second_follower_of_an_asked_chat_lists_only_its_own_unlisted_folders() {
        let (mut state, _) = state();
        let window = state.panels.add();
        state.panels.follow(MAIN, Some("hc".into()));
        assert_eq!(begin_unasked(&mut state).len(), 1);
        if let Some(following) = state.panels.following_mut(window) {
            following.expansions.toggle("hc", "src");
        }
        state.panels.follow(window, Some("hc".into()));
        assert!(
            begin_unasked(&mut state).is_empty(),
            "the chat is asked already"
        );
        assert_eq!(
            asked(&mut state, window),
            Some(("hc".into(), false, vec!["src".into()]))
        );
        if let Some(panel) = state.panels.chat_mut("hc") {
            panel.list("src", Vec::new());
        }
        assert!(begin(&mut state, window).is_none(), "listed already");
    }

    const CASES: [fn(); 6] = [
        a_failed_thread_whose_folder_is_there_is_listed_like_any_other,
        a_folder_never_made_is_said_to_be_gone_and_a_retry_lists_it,
        a_followed_chat_is_asked_for_once_its_host_knows_it_and_only_once,
        a_thread_without_its_folder_is_not_asked_for_and_is_once_it_has_one,
        a_setup_that_fails_stops_the_wait_for_the_folder,
        a_second_follower_of_an_asked_chat_lists_only_its_own_unlisted_folders,
    ];

    #[test]
    fn the_tree_is_asked_for_once_the_followed_thread_has_its_folder() {
        for case in CASES {
            case();
        }
    }

    #[tokio::test]
    async fn a_look_that_finds_nobody_waiting_wakes_nobody() {
        let (state, _daemon) = state();
        let hub = Hub::new(state, Arc::new(|| panic!("nothing changed")));
        let outcome: OutcomeSink = Arc::new(|_| {});
        ask(&hub, (&Handle::current(), &outcome));
    }
}
