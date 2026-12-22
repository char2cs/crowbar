use protocol::{PaneFrame, PaneId};

use crate::pane_host::slot::HostEvent;

pub(crate) fn slot_events(
    pane: PaneId,
    frame: PaneFrame,
) -> Vec<HostEvent> {
    match frame {
        PaneFrame::SlotAction {
            extension_id,
            action,
            params,
        } => vec![HostEvent::SlotActionRequested {
            pane,
            extension_id,
            action,
            params,
        }],
        PaneFrame::NewThreadFooterRetry => vec![HostEvent::NewThreadFooterRetried { pane }],
        _ => Vec::new(),
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeMap;

    use protocol::{CommandId, ExtensionId};

    use super::*;

    #[test]
    fn only_a_slot_frame_becomes_a_slot_event() {
        let pane = PaneId::new("p1").unwrap();
        let params = BTreeMap::from([("branch".to_owned(), "feat/x".to_owned())]);
        let extension_id = ExtensionId::new("git").unwrap();
        let action = CommandId::new("git.branch-out-retry").unwrap();
        let cases = [
            (
                PaneFrame::SlotAction {
                    extension_id: extension_id.clone(),
                    action: action.clone(),
                    params: params.clone(),
                },
                vec![HostEvent::SlotActionRequested {
                    pane: pane.clone(),
                    extension_id,
                    action,
                    params,
                }],
            ),
            (
                PaneFrame::NewThreadFooterRetry,
                vec![HostEvent::NewThreadFooterRetried { pane: pane.clone() }],
            ),
            (PaneFrame::DocumentSave, Vec::new()),
        ];
        for (frame, expected) in cases {
            assert_eq!(
                slot_events(pane.clone(), frame.clone()),
                expected,
                "{frame:?}"
            );
        }
    }
}
