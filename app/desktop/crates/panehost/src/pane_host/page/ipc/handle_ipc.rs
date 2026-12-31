use browser::BROWSER_PANE_TYPE;
use layout::Layout;
use protocol::{ExternalUrl, OpenMode, PaneId, PaneOpen, PaneTypeId, Params, decode_pane_frame};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::slot::{
    HostEvent, HostReport, Inbound, IpcMessage, Origin, is_browser, is_focus_frame, parse_hover,
};

impl PaneHost {
    pub fn handle_ipc(
        &mut self,
        inbound: impl Into<Inbound>,
        layout: &Layout,
    ) -> Result<Vec<HostEvent>> {
        match inbound.into().0 {
            Origin::Page(message) if self.is_live(&message.pane) => {
                self.handle_page(message, layout)
            },
            Origin::Host { pane, report } if self.is_live(&pane) => {
                self.handle_report(pane, report)
            },
            Origin::Page(_) | Origin::Host { .. } => Ok(Vec::new()),
        }
    }

    fn is_live(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.panes
            .get(pane)
            .is_some_and(|runtime| runtime.slot.is_some())
    }

    fn handle_page(
        &mut self,
        message: IpcMessage,
        layout: &Layout,
    ) -> Result<Vec<HostEvent>> {
        let IpcMessage { pane, text } = message;
        if is_focus_frame(&text) {
            self.page_took_keys(&pane);
            return Ok(vec![HostEvent::PageFocused { pane }]);
        }
        if let Some(hovered) = parse_hover(&text) {
            return Ok(vec![HostEvent::HoverChanged { pane, hovered }]);
        }
        let frame = match decode_pane_frame(&text) {
            Ok(frame) => frame,
            Err(error) => return self.refuse(&pane, format!("invalid message: {error}")),
        };
        if let Some(runtime) = self.panes.get_mut(&pane) {
            runtime.violations = 0;
        }
        self.on_frame(pane, frame, layout)
    }

    fn handle_report(
        &mut self,
        pane: PaneId,
        report: HostReport,
    ) -> Result<Vec<HostEvent>> {
        match report {
            HostReport::Pressed => {
                self.page_took_keys(&pane);
                Ok(vec![HostEvent::PageFocused { pane }])
            },
            HostReport::PointerMoved { x, y } => Ok(vec![HostEvent::PointerMoved { pane, x, y }]),
            HostReport::FilesDropped { paths, x, y } => self.hand_drop(pane, paths, (x, y)),
            HostReport::Browser(update) if self.is_browser_pane(&pane) => {
                Ok(vec![HostEvent::BrowserPage { pane, update }])
            },
            HostReport::Browser(_) => Ok(Vec::new()),
            HostReport::NewWindow(url) => Ok(self.open_beside(pane, url)),
            HostReport::Failed(reason) => self.fail(&pane, reason).map(|()| Vec::new()),
            HostReport::Ended => self.page_ended(&pane).map(|()| Vec::new()),
            HostReport::Oversized(bytes) => self.report_oversized(&pane, bytes),
            HostReport::Coalesced => self.report_coalesced(&pane),
        }
    }

    fn open_beside(
        &self,
        pane: PaneId,
        url: String,
    ) -> Vec<HostEvent> {
        if !self.is_browser_pane(&pane) {
            return Vec::new();
        }
        let (Ok(type_id), Ok(url)) = (PaneTypeId::new(BROWSER_PANE_TYPE), ExternalUrl::new(url))
        else {
            return Vec::new();
        };
        let open = PaneOpen {
            type_id,
            params: Params::default(),
            file: None,
            url: Some(url),
            mode: OpenMode::Kept,
        };
        vec![HostEvent::OpenRequested { from: pane, open }]
    }

    pub(crate) fn is_browser_pane(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.panes
            .get(pane)
            .is_some_and(|runtime| is_browser(&runtime.type_id))
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, ShellFrame};
    use webview::PageEvent;

    use crate::pane_host::reconcile::PaneDisplay;
    use crate::pane_host::slot::HostEvent;
    use crate::test_support::{Fixture, fixture, frames_sent, instance};

    const FOCUS: &str = r#"{"sdk":1,"kind":"shell.focus"}"#;
    const POINTER: &str = r#"{"sdk":1,"kind":"shell.pointer","x":1,"y":2}"#;

    fn two_chats_the_second_focused() -> Fixture {
        let mut f = fixture();
        let chats = [instance("p1", "core.chat"), instance("p2", "core.chat")];
        f.sync(&chats, &["p1", "p2"], Some("p2"));
        f
    }

    #[test]
    fn a_view_that_fails_to_be_created_shows_the_pane_error_state() {
        let mut f = two_chats_the_second_focused();
        let view = f.view_of("p1");
        f.mock
            .simulate_page(view, PageEvent::Failed("no portal".into()))
            .unwrap();
        assert_eq!(f.delivered(), []);
        assert_eq!(
            f.host.display(&PaneId::new("p1").unwrap()),
            PaneDisplay::Error {
                message: "no portal".into()
            }
        );
        assert_eq!(
            f.host.display(&PaneId::new("p2").unwrap()),
            PaneDisplay::Web
        );
    }

    #[test]
    fn a_press_posted_by_the_page_of_one_of_two_chats_focuses_that_chat() {
        let mut f = two_chats_the_second_focused();
        let pane = PaneId::new("p1").unwrap();
        assert_eq!(f.post("p1", FOCUS), [HostEvent::PageFocused { pane }]);
    }

    #[test]
    fn a_native_press_or_move_on_one_of_two_chats_is_reported_for_that_chat() {
        let pane = || PaneId::new("p1").unwrap();
        let cases = [
            (PageEvent::Pressed, HostEvent::PageFocused { pane: pane() }),
            (
                PageEvent::PointerMoved { x: 3.5, y: 120.0 },
                HostEvent::PointerMoved {
                    pane: pane(),
                    x: 3.5,
                    y: 120.0,
                },
            ),
        ];
        for (event, expected) in cases {
            let mut f = two_chats_the_second_focused();
            let view = f.view_of("p1");
            f.mock.simulate_page(view, event).unwrap();
            assert_eq!(f.delivered(), [expected]);
        }
    }

    #[test]
    fn a_page_cannot_post_a_drop_or_a_move_that_only_its_native_view_reports() {
        let mut f = two_chats_the_second_focused();
        let path = f.disk.file("/drop/pic.png", b"pixels");
        let paths = [path.display().to_string()];
        let drop = serde_json::json!({ "sdk": 1, "kind": "shell.files-dropped", "paths": paths, "x": 1, "y": 2 });
        let drop = drop.to_string();
        let events: Vec<HostEvent> = [drop.as_str(), POINTER]
            .into_iter()
            .flat_map(|frame| f.post("p1", frame))
            .collect();
        let native = |event: &HostEvent| {
            matches!(
                event,
                HostEvent::FilesDropped { .. } | HostEvent::PointerMoved { .. }
            )
        };
        let handed = frames_sent(&f.mock)
            .into_iter()
            .any(|frame| matches!(frame, ShellFrame::FilesDropped { .. }));
        let pane = PaneId::new("p1").unwrap();
        let readable = f.host.dropped.read(&pane, &path, 64).is_ok();
        assert_eq!(
            (events.iter().any(native), handed, readable),
            (false, false, false)
        );
    }
}
