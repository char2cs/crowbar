use crate::plan::removal::Taken;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum After {
    Nothing,
    OpenChat { chat: String, project: String },
    OpenDraft(crate::live::DraftThread),
    ComposeChat(crate::live::DraftThread),
    SelectProject(String),
    ReloadChanges,
    NameFolder,
    Place(String),
    SettleName(sidebar::RowId),
    AnnounceTaken(Taken),
}

impl After {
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
