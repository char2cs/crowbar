use crate::footer::Mode;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DraftThread {
    pub id: String,
    pub space: String,
    pub folder: String,
    pub parent: String,
    pub mode: Mode,
}

const PREFIX: &str = "draft-";

impl DraftThread {
    #[must_use]
    pub fn is_draft(chat: &str) -> bool {
        chat.starts_with(PREFIX)
    }

    pub(crate) fn placed(self) -> Self {
        let id = format!(
            "{PREFIX}{}.{}.{}.{:?}",
            self.space, self.folder, self.parent, self.mode
        );
        Self { id, ..self }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_placed_draft_is_a_draft_and_a_daemon_chat_is_not() {
        let place = DraftThread {
            id: String::new(),
            space: "p".into(),
            folder: "f".into(),
            parent: String::new(),
            mode: Mode::New,
        };
        let beside = DraftThread {
            folder: "g".into(),
            ..place.clone()
        };
        let drafted = place.clone().placed();
        assert_eq!(drafted.id, place.placed().id, "the same place again");
        assert!(DraftThread::is_draft(&drafted.id), "{}", drafted.id);
        assert_ne!(drafted.id, beside.placed().id, "another place");
        assert!(!DraftThread::is_draft("u1"));
    }
}
