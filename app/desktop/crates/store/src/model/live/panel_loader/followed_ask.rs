use std::sync::Arc;

use tokio::runtime::Handle;

use crate::model::live::OutcomeSink;
use crate::model::live::panel_loader::load_reported;
use crate::model::live::state::{Hub, State};

type Asked = (String, daemonapi::Client, Vec<String>);

fn begin(state: &mut State) -> Option<Asked> {
    let chat = state.panels.chat.clone()?;
    let client = state.client_of_chat(&chat)?;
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
    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_followed_chat_is_asked_for_once_its_host_knows_it_and_only_once() {
        let (mut state, _) = state();
        state.panels.follow(Some("unknown".into()));
        assert!(begin(&mut state).is_none(), "no host knows the chat yet");
        state.panels.follow(Some("hc".into()));
        let asked = begin(&mut state).map(|(chat, ..)| chat);
        assert_eq!(asked.as_deref(), Some("hc"));
        assert!(begin(&mut state).is_none(), "asked already");
    }
}
