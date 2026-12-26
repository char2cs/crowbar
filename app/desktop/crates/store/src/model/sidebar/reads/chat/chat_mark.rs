use sidebar::Mark;

use crate::Store;
use crate::model::live::{Entities, State};
use crate::model::sidebar::reads::space_icons;

impl Store {
    #[must_use]
    pub fn chat_mark(
        &self,
        chat: &str,
    ) -> Option<Mark> {
        self.hub.read(|state| of(state, chat))
    }
}

fn of(
    state: &State,
    chat: &str,
) -> Option<Mark> {
    let (store, record) = state
        .hosts
        .iter()
        .find_map(|slot| Some((&slot.store, slot.store.threads.get(chat)?)))?;
    space_mark(state, store, &record.space_id)
}

fn space_mark(
    state: &State,
    store: &Entities,
    project: &str,
) -> Option<Mark> {
    let record = store.spaces.get(project)?;
    Some(space_icons::mark(state, record)).filter(|mark| *mark != Mark::Fallback)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{state, store_of};

    const ENTITIES: [(&str, &str, &str); 4] = [
        ("space", "p", r#"{"id":"p","name":"A","avatarEmoji":"🌲"}"#),
        ("space", "bare", r#"{"id":"bare","name":"B"}"#),
        ("thread", "home", r#"{"thread":"home","spaceId":"p"}"#),
        (
            "thread",
            "nothing",
            r#"{"thread":"nothing","spaceId":"bare"}"#,
        ),
    ];

    #[test]
    fn a_chats_mark_is_its_space_logo_else_none() {
        let (mut state, _) = state();
        state.hosts[0].store = store_of(&ENTITIES);
        let cases = [
            ("home", Some(Mark::Emoji("🌲".into()))),
            ("nothing", None),
            ("missing", None),
        ];
        for (chat, expected) in cases {
            assert_eq!(of(&state, chat), expected, "{chat}");
        }
    }
}
