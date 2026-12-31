use protocol::{PaneFrame, PaneId};

use super::wish_frames::wish_events;
use crate::pane_host::slot::HostEvent;

pub(crate) fn document_events(
    pane: PaneId,
    frame: PaneFrame,
) -> Vec<HostEvent> {
    let event = match frame {
        PaneFrame::DocumentEdit { text, revision } => HostEvent::DocumentEdited {
            pane,
            text,
            revision,
        },
        PaneFrame::DocumentShowSource => HostEvent::SourceRequested { pane },
        PaneFrame::DocumentSave => HostEvent::DocumentSaveRequested { pane },
        frame => return wish_events(pane, frame),
    };
    vec![event]
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_document_frame_becomes_a_document_event() {
        let pane = PaneId::new("p1").unwrap();
        let saved = HostEvent::DocumentSaveRequested { pane: pane.clone() };
        let shown = HostEvent::SourceRequested { pane: pane.clone() };
        let cases = [
            (PaneFrame::DocumentSave, vec![saved]),
            (PaneFrame::DocumentShowSource, vec![shown]),
            (PaneFrame::WindowMove, Vec::new()),
        ];
        for (frame, expected) in cases {
            let told = format!("{frame:?}");
            assert_eq!(document_events(pane.clone(), frame), expected, "{told}");
        }
    }
}
