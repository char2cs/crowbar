use layout::Layout;
use protocol::decode_pane_frame;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::slot::{
    HostEvent, IpcMessage, IpcNotice, browser_event, focus_report, parse_hover, pointer_report,
};

fn hover_report(message: &IpcMessage) -> Option<HostEvent> {
    parse_hover(&message.text).map(|hovered| HostEvent::HoverChanged {
        pane: message.pane.clone(),
        hovered,
    })
}

impl PaneHost {
    pub fn handle_ipc(
        &mut self,
        message: IpcMessage,
        layout: &Layout,
    ) -> Result<Vec<HostEvent>> {
        let live = self
            .panes
            .get(&message.pane)
            .is_some_and(|runtime| runtime.slot.is_some());
        if !live {
            return Ok(Vec::new());
        }
        let type_id = self
            .panes
            .get(&message.pane)
            .map(|runtime| &runtime.type_id);
        if let Some(event) = focus_report(&message) {
            return Ok(vec![event]);
        }
        if let Some(dropped) = self.hand_drop(&message) {
            return dropped;
        }
        if let Some(events) = type_id.and_then(|type_id| browser_event(&message, type_id)) {
            return Ok(events);
        }
        let report = hover_report(&message).or_else(|| pointer_report(&message));
        if let Some(event) = report {
            return Ok(vec![event]);
        }
        if let Some(notice) = IpcNotice::parse(&message.text) {
            return self.report_notice(&message.pane, notice);
        }
        let frame = match decode_pane_frame(&message.text) {
            Ok(frame) => frame,
            Err(error) => return self.refuse(&message.pane, format!("invalid message: {error}")),
        };
        if let Some(runtime) = self.panes.get_mut(&message.pane) {
            runtime.violations = 0;
        }
        self.on_frame(message.pane, frame, layout)
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use crate::catalog::PaneLifecycle;
    use crate::slot::{HostEvent, IpcMessage};
    use crate::test_support::{browser_at, fixture, pane_type};

    #[test]
    fn a_press_on_a_browser_page_focuses_its_pane() {
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::Parkable))
            .unwrap();
        f.sync(&[browser_at("b1", "https://example.com/")], &["b1"], None);
        let pane = PaneId::new("b1").unwrap();
        let press = IpcMessage {
            pane: pane.clone(),
            text: r#"{"sdk":1,"kind":"shell.focus"}"#.into(),
        };
        assert_eq!(f.ipc(press), [HostEvent::PageFocused { pane }]);
    }
}
