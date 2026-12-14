use protocol::{PaneFrame, PaneId};

use crate::pane_host::lifecycle::toast_frames::toast_events;
use crate::slot::HostEvent;

pub(crate) fn modal_events(
    pane: PaneId,
    frame: PaneFrame,
) -> Vec<HostEvent> {
    let event = match frame {
        PaneFrame::ModalClose { result } => HostEvent::ModalClosed { pane, result },
        PaneFrame::ModalSetTitle { title } => HostEvent::TitleChanged { pane, title },
        PaneFrame::ModalSetBusy { busy } => HostEvent::ModalBusy { pane, busy },
        PaneFrame::ModalHandlesDismiss => HostEvent::ModalHandlesDismiss { pane },
        PaneFrame::ModalDismissAnswer { close } => HostEvent::ModalDismissAnswered { pane, close },
        frame => return toast_events(pane, frame),
    };
    vec![event]
}

#[cfg(test)]
mod tests {
    use protocol::PaneTitle;

    use super::*;

    fn assert_events<const N: usize>(
        pane: &PaneId,
        cases: [(PaneFrame, Option<HostEvent>); N],
    ) {
        for (frame, expected) in cases {
            let events = modal_events(pane.clone(), frame.clone());
            assert_eq!(
                events,
                expected.into_iter().collect::<Vec<_>>(),
                "{frame:?}"
            );
        }
    }

    #[test]
    fn only_a_modal_frame_becomes_a_modal_event() {
        let pane = PaneId::new("p1").unwrap();
        let title = PaneTitle::new("Delete repository").unwrap();
        let cases = [
            (
                PaneFrame::ModalClose { result: None },
                Some(HostEvent::ModalClosed {
                    pane: pane.clone(),
                    result: None,
                }),
            ),
            (
                PaneFrame::ModalSetTitle {
                    title: title.clone(),
                },
                Some(HostEvent::TitleChanged {
                    pane: pane.clone(),
                    title,
                }),
            ),
            (
                PaneFrame::ModalSetBusy { busy: true },
                Some(HostEvent::ModalBusy {
                    pane: pane.clone(),
                    busy: true,
                }),
            ),
        ];
        assert_events(&pane, cases);
    }

    #[test]
    fn a_page_s_dismissal_frames_become_their_events() {
        let pane = PaneId::new("p1").unwrap();
        let cases = [
            (
                PaneFrame::ModalHandlesDismiss,
                Some(HostEvent::ModalHandlesDismiss { pane: pane.clone() }),
            ),
            (
                PaneFrame::ModalDismissAnswer { close: false },
                Some(HostEvent::ModalDismissAnswered {
                    pane: pane.clone(),
                    close: false,
                }),
            ),
        ];
        for (frame, expected) in cases {
            let events = modal_events(pane.clone(), frame.clone());
            assert_eq!(
                events,
                expected.into_iter().collect::<Vec<_>>(),
                "{frame:?}"
            );
        }
    }

    #[test]
    fn any_other_frame_is_not_a_modal_event() {
        let pane = PaneId::new("p1").unwrap();
        assert_eq!(modal_events(pane, PaneFrame::SetDirty { dirty: true }), []);
    }
}
