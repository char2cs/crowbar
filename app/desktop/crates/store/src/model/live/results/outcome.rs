use std::sync::Arc;

use sidebar::RowId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Outcome {
    OpenChat {
        chat: String,
        project: String,
    },
    OpenDraft(crate::model::live::DraftThread),
    ComposeChat(crate::model::live::DraftThread),
    PickDescriptor,
    PairHost,
    AddDevice,
    ClearBrowsingData,
    CopyText(String),
    NameRow {
        row: RowId,
        name: String,
    },
    Failed(String),
    Noted(String),
    Refused {
        title: String,
        reason: String,
    },
    Alert {
        title: String,
        message: String,
    },
    FileChanged {
        thread: String,
        path: String,
    },
    FileMoved(crate::model::live::FileMove),
    FilesSynced {
        thread: String,
    },
    RemovalRefused {
        row: RowId,
        reason: String,
    },
    Added(String),
    NeedsApproval {
        extension: String,
        message: String,
    },
    RowKept(RowId),
    MoveUnanswered(RowId),
    Footer {
        pane: String,
        space: String,
        contributors: Vec<crate::footer::Contributor>,
    },
    OpenIdeTab {
        extension: String,
        tab: String,
        params: Vec<(String, String)>,
    },
    Attach {
        pane: String,
        type_id: String,
        blob_key: String,
    },
    AskedFrom {
        origin: crate::model::live::Origin,
        then: Box<Outcome>,
    },
    Answered {
        asked: crate::model::live::Asked,
        then: Box<Outcome>,
    },
    ShowPanel(sidebar::ExtensionPanel),
    EnterFolder(String),
    RevealFolder(String),
    AlsoRemoved {
        titles: Vec<String>,
    },
    PageAnswered {
        pane: String,
        request: protocol::RequestId,
        result: Result<serde_json::Value, protocol::RpcError>,
    },
    ExtensionsChanged(protocol::HostId),
    HostBack(String),
    ExtensionEvent {
        host: String,
        extension: String,
        space: String,
        name: String,
        payload: serde_json::Value,
    },
}

impl Outcome {
    #[must_use]
    pub fn answering(
        self,
        asked: crate::model::live::Asked,
    ) -> Self {
        let then = Box::new(self);
        Self::Answered { asked, then }
    }
}

pub type OutcomeSink = Arc<dyn Fn(Outcome) + Send + Sync>;

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::Asked;

    #[test]
    fn an_answer_keeps_what_is_told_and_the_command_it_belongs_to() {
        let told = Outcome::Failed("No answer".to_owned());
        let asked = Asked::record("hosts", "lab");
        let then = Box::new(told.clone());
        assert_eq!(
            told.answering(asked.clone()),
            Outcome::Answered { asked, then }
        );
    }
}
