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
    ExtensionEvent {
        host: String,
        extension: String,
        space: String,
        name: String,
        payload: serde_json::Value,
    },
}

pub type OutcomeSink = Arc<dyn Fn(Outcome) + Send + Sync>;
