use crate::panes::saved_file;
#[derive(Debug, Clone, PartialEq)]
pub enum DocumentRequest {
    Read {
        pane: protocol::PaneId,
        read: Result<store::DocumentText, editor::OpenFailure>,
    },
    Retry {
        pane: protocol::PaneId,
    },
    Dirty {
        pane: protocol::PaneId,
        dirty: bool,
    },
    Save {
        pane: protocol::PaneId,
    },
    SaveGone {
        pane: protocol::PaneId,
    },
    SaveAsFree {
        pane: protocol::PaneId,
        path: protocol::DocumentPath,
    },
    SaveAsTaken {
        pane: protocol::PaneId,
        path: protocol::DocumentPath,
    },
    SaveAsFailed {
        pane: protocol::PaneId,
        reason: String,
    },
    StillGone {
        pane: protocol::PaneId,
    },
    Paused {
        pane: protocol::PaneId,
    },
    Saved {
        pane: protocol::PaneId,
        text: store::DocumentText,
    },
    SaveConflicted {
        pane: protocol::PaneId,
    },
    SavedAs {
        pane: protocol::PaneId,
        saved: saved_file::SavedFile,
    },
    DiskRead {
        pane: protocol::PaneId,
        text: store::DocumentText,
        since: crate::SaveMark,
    },
    Reloaded {
        pane: protocol::PaneId,
        text: store::DocumentText,
        since: crate::SaveMark,
    },
    CompareFailed {
        pane: protocol::PaneId,
    },
    DiskMissing {
        pane: protocol::PaneId,
        failure: editor::OpenFailure,
        since: crate::SaveMark,
    },
    PageEdited {
        pane: protocol::PaneId,
        text: (String, u64),
    },
    ShowSource {
        pane: protocol::PaneId,
    },
    ShowRich {
        pane: protocol::PaneId,
    },
    Preview {
        pane: protocol::PaneId,
    },
    Definition {
        pane: protocol::PaneId,
        path: String,
        at: (u32, u32),
    },
    DefinitionOutside {
        pane: protocol::PaneId,
        path: String,
    },
    SaveFailed {
        pane: protocol::PaneId,
        reason: String,
    },
    RereadFailed {
        pane: protocol::PaneId,
        reason: String,
    },
    SaveAbandoned {
        pane: protocol::PaneId,
    },
    Said(store::Outcome),
}
