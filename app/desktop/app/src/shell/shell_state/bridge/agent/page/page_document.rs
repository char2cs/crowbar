use panehost::HostEvent;

use crate::panes::surface::editor::document::document_request::DocumentRequest;

pub(crate) fn page_document(event: &HostEvent) -> Option<DocumentRequest> {
    match event {
        HostEvent::DocumentEdited {
            pane,
            text,
            revision,
        } => Some(DocumentRequest::PageEdited {
            pane: pane.clone(),
            text: (text.clone(), *revision),
        }),
        HostEvent::SourceRequested { pane } => {
            Some(DocumentRequest::ShowSource { pane: pane.clone() })
        },
        HostEvent::DocumentSaveRequested { pane } => {
            Some(DocumentRequest::Save { pane: pane.clone() })
        },
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    #[test]
    fn a_page_s_document_frames_become_requests_of_its_file_pane() {
        let pane = PaneId::new("f1").unwrap();
        let cases = [
            (
                HostEvent::DocumentEdited {
                    pane: pane.clone(),
                    text: "# Title".into(),
                    revision: 2,
                },
                Some(DocumentRequest::PageEdited {
                    pane: pane.clone(),
                    text: ("# Title".into(), 2),
                }),
            ),
            (
                HostEvent::SourceRequested { pane: pane.clone() },
                Some(DocumentRequest::ShowSource { pane: pane.clone() }),
            ),
            (
                HostEvent::DocumentSaveRequested { pane: pane.clone() },
                Some(DocumentRequest::Save { pane: pane.clone() }),
            ),
            (HostEvent::Mounted { pane }, None),
        ];
        for (event, expected) in cases {
            assert_eq!(page_document(&event), expected, "{event:?}");
        }
    }
}
