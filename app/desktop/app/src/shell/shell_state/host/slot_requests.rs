use std::collections::BTreeMap;

use panehost::HostEvent;
use protocol::{CommandId, ExtensionId, PaneId};
use store::extensions::SlotAction;

#[derive(Debug, Default, PartialEq)]
pub(crate) struct SlotRequests {
    pub(crate) footer_retries: Vec<PaneId>,
    pub(crate) actions: Vec<(PaneId, SlotAction)>,
    pub(crate) attaches: Vec<(PaneId, SlotAttach)>,
}

#[derive(Debug, PartialEq, Eq)]
pub(crate) struct SlotAttach {
    pub(crate) extension: String,
    pub(crate) attachment_type: String,
    pub(crate) blob: String,
}

fn requested(
    extension_id: &ExtensionId,
    action: &CommandId,
    params: BTreeMap<String, String>,
) -> SlotAction {
    SlotAction {
        extension: extension_id.as_str().to_owned(),
        action: action.as_str().to_owned(),
        params,
    }
}

impl SlotRequests {
    pub(crate) fn note(
        &mut self,
        event: HostEvent,
    ) -> Option<HostEvent> {
        match event {
            HostEvent::NewThreadFooterRetried { pane } => self.footer_retries.push(pane),
            HostEvent::SlotActionRequested {
                pane,
                extension_id,
                action,
                params,
            } => self
                .actions
                .push((pane, requested(&extension_id, &action, params))),
            HostEvent::SlotAttachRequested {
                pane,
                extension_id,
                attachment_type,
                blob,
            } => self.attaches.push((
                pane,
                SlotAttach {
                    extension: extension_id.as_str().to_owned(),
                    attachment_type: attachment_type.as_str().to_owned(),
                    blob: blob.as_str().to_owned(),
                },
            )),
            other => return Some(other),
        }
        None
    }
}

#[cfg(test)]
mod tests {
    use protocol::DisplayText;

    use super::*;

    #[test]
    fn only_a_slot_request_is_taken_and_any_other_event_is_given_back() {
        let pane = PaneId::new("p1").unwrap();
        let mut requests = SlotRequests::default();
        let params = [("branch".to_owned(), "feat/x".to_owned())];
        let asked = HostEvent::SlotActionRequested {
            pane: pane.clone(),
            extension_id: ExtensionId::new("git").unwrap(),
            action: CommandId::new("git.branch-out-retry").unwrap(),
            params: params.clone().into(),
        };
        let retried = HostEvent::NewThreadFooterRetried { pane: pane.clone() };
        let other = HostEvent::HoverChanged {
            pane: pane.clone(),
            hovered: true,
        };
        assert_eq!(requests.note(asked), None);
        assert_eq!(requests.note(retried), None);
        let attach = HostEvent::SlotAttachRequested {
            pane: pane.clone(),
            extension_id: ExtensionId::new("draw").unwrap(),
            attachment_type: DisplayText::new("drawing").unwrap(),
            blob: DisplayText::new("blob-1").unwrap(),
        };
        assert_eq!(requests.note(attach), None);
        assert_eq!(requests.note(other.clone()), Some(other));
        let action = SlotAction {
            extension: "git".to_owned(),
            action: "git.branch-out-retry".to_owned(),
            params: params.into(),
        };
        assert_eq!(requests.actions, [(pane.clone(), action)]);
        assert_eq!(requests.footer_retries, std::slice::from_ref(&pane));
        let attached = SlotAttach {
            extension: "draw".to_owned(),
            attachment_type: "drawing".to_owned(),
            blob: "blob-1".to_owned(),
        };
        assert_eq!(requests.attaches, [(pane, attached)]);
    }
}
