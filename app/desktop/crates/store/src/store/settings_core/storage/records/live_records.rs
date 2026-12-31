use settings::{Confirm, Line, Record, RecordAction, Tone};

use crate::model::live::HostSlot;
use crate::model::live::State;
use crate::model::live::ThreadRecord;
use crate::model::sidebar::rows::title_of;

pub(crate) const KILL: &str = "kill";

pub(crate) fn sessions(state: &State) -> Vec<Record> {
    let Some(slot) = state.engine_slot() else {
        return Vec::new();
    };
    let mut chats: Vec<&ThreadRecord> = slot
        .store
        .threads
        .values()
        .filter(|chat| !chat.live_runner_id.is_empty())
        .collect();
    chats.sort_by(|a, b| {
        a.created_at
            .cmp(&b.created_at)
            .then_with(|| a.thread.cmp(&b.thread))
    });
    chats.into_iter().map(|chat| session(slot, chat)).collect()
}

fn session(
    slot: &HostSlot,
    chat: &ThreadRecord,
) -> Record {
    let title = title_of(&chat.title);
    Record::new(chat.thread.as_str(), title)
        .status(session_tone(chat))
        .line(Line::plain(slot.spec.name.as_str()))
        .action(kill(chat, title))
}

fn kill(
    chat: &ThreadRecord,
    title: &str,
) -> RecordAction {
    let question = sidebar::Question::kill(sidebar::RowId::from(chat.thread.as_str()), title);
    let confirm = Confirm::new(question.title, question.body, question.confirm);
    RecordAction::new(KILL, "skull", format!("Kill the agent on {title}"))
        .labelled("Kill")
        .confirm(confirm)
}

pub(crate) fn session_title(
    state: &State,
    chat: &str,
) -> String {
    let record = state
        .hosts
        .iter()
        .find_map(|slot| slot.store.threads.get(chat));
    record.map_or_else(
        || chat.to_owned(),
        |record| title_of(&record.title).to_owned(),
    )
}

pub(crate) fn session_space(
    state: &State,
    chat: &str,
) -> Option<String> {
    state
        .hosts
        .iter()
        .find_map(|slot| slot.store.threads.get(chat))
        .map(|record| record.space_id.clone())
}

fn session_tone(chat: &ThreadRecord) -> Tone {
    if chat.is_running() {
        return Tone::Pending;
    }
    Tone::Success
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{box_daemon, box_slot, state};

    #[test]
    fn only_chats_with_a_running_agent_are_sessions() {
        let (state, _) = state();
        let sessions = sessions(&state);
        assert_eq!(sessions.iter().map(Record::id).collect::<Vec<_>>(), ["bo"]);
    }

    #[test]
    fn active_sessions_list_only_the_chosen_hosts_chats() {
        let (mut state, _) = state();
        state.add_host(box_slot(box_daemon()));
        let cases = [(None, "bo"), (Some("box"), "bc")];
        for (chosen, chat) in cases {
            state.engine_host = chosen.map(str::to_owned);
            let listed = sessions(&state);
            let ids: Vec<&str> = listed.iter().map(Record::id).collect();
            assert_eq!(ids, [chat], "{chosen:?}");
        }
    }

    #[test]
    fn a_session_is_killed_through_develop_s_question() {
        let (state, _) = state();
        let sessions = sessions(&state);
        let confirm = Confirm::new(
            "Kill the agent on “Idea”?",
            "It stops now, even mid-turn. The conversation is kept and resumes when reopened.",
            "Kill agent",
        );
        let want = RecordAction::new(KILL, "skull", "Kill the agent on Idea")
            .labelled("Kill")
            .confirm(confirm);
        assert_eq!(sessions[0].offered_action(), Some(&want));
    }
}
