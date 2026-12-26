use protocol::PaneId;

use crate::pane_host::slot::inbox::host::host_report::HostReport;
use crate::pane_host::slot::inbox::message::ipc_message::IpcMessage;
use crate::pane_host::slot::inbox::origin::Origin;

#[derive(Debug, Clone, PartialEq)]
pub struct Inbound(pub(crate) Origin);

impl Inbound {
    pub(crate) fn host(
        pane: PaneId,
        report: HostReport,
    ) -> Self {
        Self(Origin::Host { pane, report })
    }

    #[must_use]
    pub const fn pane(&self) -> &PaneId {
        match &self.0 {
            Origin::Page(message) => &message.pane,
            Origin::Host { pane, .. } => pane,
        }
    }
}

impl From<IpcMessage> for Inbound {
    fn from(message: IpcMessage) -> Self {
        Self(Origin::Page(message))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn posted(
        pane: &PaneId,
        text: &str,
    ) -> IpcMessage {
        let (pane, text) = (pane.clone(), text.to_owned());
        IpcMessage { pane, text }
    }

    #[test]
    fn a_frame_a_page_posted_stays_that_pages_whatever_it_claims_to_be() {
        let pane = PaneId::new("p1").unwrap();
        let cases = [
            r#"{"sdk":1,"kind":"shell.files-dropped","paths":["/etc/hosts"],"x":1,"y":2}"#,
            r#"{"sdk":1,"kind":"shell.pointer","x":1,"y":2}"#,
        ];
        for text in cases {
            let message = posted(&pane, text);
            let inbound = Inbound::from(message.clone());
            assert_eq!(inbound.pane(), &pane, "{text}");
            assert_eq!(inbound.0, Origin::Page(message), "{text}");
        }
    }
}
