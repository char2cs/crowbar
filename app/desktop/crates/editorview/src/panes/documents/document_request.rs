use panehost::HostEvent;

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

impl DocumentRequest {
    #[must_use]
    pub fn of_page(event: &HostEvent) -> Option<Self> {
        match event {
            HostEvent::DocumentEdited {
                pane,
                text,
                revision,
            } => Some(Self::PageEdited {
                pane: pane.clone(),
                text: (text.clone(), *revision),
            }),
            HostEvent::SourceRequested { pane } => Some(Self::ShowSource { pane: pane.clone() }),
            HostEvent::DocumentSaveRequested { pane } => Some(Self::Save { pane: pane.clone() }),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    #[test]
    fn a_page_s_document_frames_become_requests_of_its_file_pane() {
        let pane = PaneId::new("f1").unwrap();
        let edited = HostEvent::DocumentEdited {
            pane: pane.clone(),
            text: "# Title".into(),
            revision: 2,
        };
        let source = HostEvent::SourceRequested { pane: pane.clone() };
        let save = HostEvent::DocumentSaveRequested { pane: pane.clone() };
        let mounted = HostEvent::Mounted { pane: pane.clone() };
        let text = ("# Title".to_owned(), 2);
        let at = || pane.clone();
        let cases = [
            (
                edited,
                Some(DocumentRequest::PageEdited { pane: at(), text }),
            ),
            (source, Some(DocumentRequest::ShowSource { pane: at() })),
            (save, Some(DocumentRequest::Save { pane: at() })),
            (mounted, None),
        ];
        for (event, expected) in cases {
            assert_eq!(DocumentRequest::of_page(&event), expected, "{event:?}");
        }
    }
}
