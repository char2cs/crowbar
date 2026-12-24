use crate::model::sidebar::plan::execution::outcome::follow_up::Followed;
use crate::model::sidebar::plan::mutation::taken::Taken;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum After {
    Nothing,
    OpenChat {
        chat: String,
        project: String,
    },
    OpenDraft(crate::model::live::DraftThread),
    ComposeChat(crate::model::live::DraftThread),
    Reveal(String),
    MoveFile(crate::model::live::FileMove),
    SelectProject(String),
    NameFolder {
        id: String,
        name: String,
    },
    AnnounceTaken(Taken),
    FollowUp(Followed),
    Open {
        followed: Followed,
        opens: keymap::Opens,
    },
}

impl After {
    pub(crate) fn asked_from(
        self,
        origin: crate::model::live::Origin,
    ) -> Self {
        match self {
            Self::FollowUp(followed) => Self::FollowUp(followed.asked_from(origin)),
            Self::Open { followed, opens } => Self::Open {
                followed: followed.asked_from(origin),
                opens,
            },
            other => other,
        }
    }

    pub(crate) fn move_file(
        thread: &str,
        (from, to): (&str, &str),
    ) -> Self {
        Self::MoveFile(crate::model::live::FileMove {
            thread: thread.to_owned(),
            from: from.to_owned(),
            to: to.to_owned(),
        })
    }

    pub(crate) fn open_chat(
        chat: &str,
        project: &str,
    ) -> Self {
        Self::OpenChat {
            chat: chat.to_owned(),
            project: project.to_owned(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_opened_chat_keeps_the_project_that_made_it_apart_from_its_id() {
        let (chat, project) = ("c".into(), "p".into());
        assert_eq!(
            After::open_chat("c", "p"),
            After::OpenChat { chat, project }
        );
    }
}
