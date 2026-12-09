mod asked;

use std::sync::Arc;

use tokio::runtime::Handle;

use crate::live::OutcomeSink;
use crate::live::held::Follower;
use crate::live::panel_loader::followed_ask::asked::Asked;
use crate::live::panel_loader::{load_changes, load_reported};
use crate::live::state::{Hub, State};

fn begin(
    state: &mut State,
    follower: Follower,
) -> Option<Asked> {
    let chat = state.panels.chat_of(follower)?.to_owned();
    let client = state.client_of_chat(&chat)?;
    let workspace = crate::reads::files::followed_workspace_id(state, follower).to_owned();
    let expanded = state
        .panels
        .following(follower)?
        .expansions
        .paths(&workspace);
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

fn unasked(
    state: &State,
    follower: Follower,
) -> bool {
    let chat = state.panels.chat_of(follower);
    let panel = chat.and_then(|chat| state.panels.chat(chat));
    panel.is_some_and(|panel| !panel.asked())
}

fn begin_unasked(state: &mut State) -> Vec<Asked> {
    let followers = state.panels.followers();
    let unanswered: Vec<Follower> = followers
        .into_iter()
        .filter(|follower| unasked(state, *follower))
        .collect();
    unanswered
        .into_iter()
        .filter_map(|follower| begin(state, follower))
        .collect()
}

pub(crate) fn ask(
    hub: &Arc<Hub>,
    (handle, outcome): (&Handle, &OutcomeSink),
) {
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
    if first {
        load_changes(hub, &client, &chat).await;
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    type Seen = (String, bool, Vec<String>);

    fn asked(
        state: &mut State,
        follower: Follower,
    ) -> Option<Seen> {
        begin(state, follower).map(|asked| (asked.chat, asked.first, asked.open))
    }

    #[test]
    fn a_followed_chat_is_asked_for_once_its_host_knows_it_and_only_once() {
        let (mut state, _) = state();
        state.panels.follow(Follower::MAIN, Some("unknown".into()));
        assert!(
            begin(&mut state, Follower::MAIN).is_none(),
            "no host knows the chat yet"
        );
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        let first = asked(&mut state, Follower::MAIN);
        assert_eq!(first, Some(("hc".into(), true, Vec::new())));
        assert!(begin(&mut state, Follower::MAIN).is_none(), "asked already");
    }

    #[test]
    fn a_second_follower_of_an_asked_chat_lists_only_its_own_unlisted_folders() {
        let (mut state, _) = state();
        let window = state.panels.add();
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        assert_eq!(begin_unasked(&mut state).len(), 1);
        if let Some(following) = state.panels.following_mut(window) {
            following.expansions.toggle("hw", "src");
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
}
