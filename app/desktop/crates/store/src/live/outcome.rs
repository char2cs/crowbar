use std::sync::Arc;

use sidebar::RowId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Outcome {
    OpenChat {
        chat: String,
        project: String,
    },
    OpenDraft(crate::live::DraftThread),
    ComposeChat(crate::live::DraftThread),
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
    FilesSynced {
        thread: String,
    },
    RemovalRefused {
        row: RowId,
        reason: String,
    },
    Added(String),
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
        extension: String,
        type_id: String,
        blob_key: String,
    },
    ShowPanel(sidebar::ExtensionPanel),
    EnterFolder(String),
    RevealFolder(String),
    AlsoRemoved {
        titles: Vec<String>,
    },
}

pub type OutcomeSink = Arc<dyn Fn(Outcome) + Send + Sync>;
