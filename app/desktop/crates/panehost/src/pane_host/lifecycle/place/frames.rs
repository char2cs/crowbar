mod modal_frames;
mod slot_frames;
mod toast_frames;

use layout::Layout;
use protocol::{PaneFrame, PaneId};

use self::modal_frames::modal_events;
use self::slot_frames::slot_events;
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::context::setting_event;
use crate::pane_host::slot::HostEvent;

impl PaneHost {
    pub(crate) fn on_frame(
        &mut self,
        pane: PaneId,
        frame: PaneFrame,
        layout: &Layout,
    ) -> Result<Vec<HostEvent>> {
        let event = match frame {
            PaneFrame::Register { type_id, .. } => {
                return self.registered(pane, &type_id, layout);
            },
            PaneFrame::SetTitle { title } => HostEvent::TitleChanged { pane, title },
            PaneFrame::SetParams { params } => self.page_keyed(pane, params),
            PaneFrame::SetState { state } => HostEvent::StateChanged { pane, state },
            PaneFrame::SetDirty { dirty } => HostEvent::DirtyChanged { pane, dirty },
            PaneFrame::SetHeight { height } => HostEvent::HeightWanted { pane, height },
            PaneFrame::Open(open) => HostEvent::OpenRequested { from: pane, open },
            frame @ (PaneFrame::Request { .. }
            | PaneFrame::Subscribe { .. }
            | PaneFrame::Unsubscribe { .. }
            | PaneFrame::PanelContext) => return self.on_page_call(&pane, frame, layout),
            frame @ (PaneFrame::SlotAction { .. } | PaneFrame::NewThreadFooterRetry) => {
                return Ok(slot_events(pane, frame));
            },
            frame @ PaneFrame::SettingsSet { .. } => return Ok(setting_event(pane, frame)),
            PaneFrame::RunCommand { command } => HostEvent::CommandRequested { pane, command },
            PaneFrame::OpenExternal { url } => HostEvent::OpenExternal { url },
            PaneFrame::Reveal { path } => HostEvent::Reveal { path },
            PaneFrame::DocumentEdit { text, revision } => edited(pane, (text, revision)),
            PaneFrame::DocumentShowSource => HostEvent::SourceRequested { pane },
            PaneFrame::DocumentSave => HostEvent::DocumentSaveRequested { pane },
            frame @ (PaneFrame::WindowMove | PaneFrame::WindowClose) => {
                return self.window_asked(pane, &frame);
            },
            frame @ (PaneFrame::Toast(_)
            | PaneFrame::ToastClose { .. }
            | PaneFrame::OpenRefused { .. }
            | PaneFrame::ModalClose { .. }
            | PaneFrame::ModalSetTitle { .. }
            | PaneFrame::ModalSetBusy { .. }
            | PaneFrame::ModalHandlesDismiss
            | PaneFrame::ModalDismissAnswer { .. }) => return Ok(modal_events(pane, frame)),
            PaneFrame::OpenFile { .. }
            | PaneFrame::OpenRow { .. }
            | PaneFrame::OpenThread { .. }
            | PaneFrame::NewThread { .. }
            | PaneFrame::OpenSettings => return Ok(Vec::new()),
        };
        Ok(vec![event])
    }
}

fn edited(
    pane: PaneId,
    (text, revision): (String, u64),
) -> HostEvent {
    HostEvent::DocumentEdited {
        pane,
        text,
        revision,
    }
}

#[cfg(test)]
mod tests {
    use protocol::{
        CommandId, DisplayText, FolderId, PaneState, PaneTitle, Params, SpacePath, ThreadId, encode,
    };
    use serde_json::json;

    use super::*;
    use crate::pane_host::reconcile::PaneDisplay;
    use crate::pane_host::slot::IpcMessage;
    use crate::test_support::{Fixture, fixture, instance};

    pub(crate) fn started() -> Fixture {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        f
    }

    fn post(
        f: &mut Fixture,
        frame: &PaneFrame,
    ) -> Vec<HostEvent> {
        let text = encode(frame).unwrap();
        f.ipc(IpcMessage {
            pane: PaneId::new("p1").unwrap(),
            text,
        })
    }

    type Case = (&'static str, PaneFrame, HostEvent);

    fn assert_events(cases: Vec<Case>) {
        for (name, frame, expected) in cases {
            assert_eq!(post(&mut started(), &frame), [expected], "{name}");
        }
    }

    #[test]
    fn content_frames_become_their_events() {
        let pane = PaneId::new("p1").unwrap();
        let title = PaneTitle::new("Hi").unwrap();
        let state = PaneState::new(json!({"k": 1})).unwrap();
        let params = Params::default().with("threadId", "c1").unwrap();
        let cases: Vec<Case> = vec![
            (
                "a title frame",
                PaneFrame::SetTitle {
                    title: title.clone(),
                },
                HostEvent::TitleChanged {
                    pane: pane.clone(),
                    title,
                },
            ),
            (
                "a state frame",
                PaneFrame::SetState {
                    state: state.clone(),
                },
                HostEvent::StateChanged {
                    pane: pane.clone(),
                    state,
                },
            ),
            (
                "a params frame",
                PaneFrame::SetParams {
                    params: params.clone(),
                },
                HostEvent::ParamsChanged { pane, params },
            ),
        ];
        assert_events(cases);
    }

    #[test]
    fn control_frames_become_their_events() {
        let pane = PaneId::new("p1").unwrap();
        let command = CommandId::new("palette.open").unwrap();
        let cases: Vec<Case> = vec![
            (
                "a dirty frame",
                PaneFrame::SetDirty { dirty: true },
                HostEvent::DirtyChanged {
                    pane: pane.clone(),
                    dirty: true,
                },
            ),
            (
                "a command frame",
                PaneFrame::RunCommand {
                    command: command.clone(),
                },
                HostEvent::CommandRequested {
                    pane: pane.clone(),
                    command,
                },
            ),
        ];
        assert_events(cases);
    }

    #[test]
    fn the_new_thread_footer_retry_frame_becomes_its_event() {
        let pane = PaneId::new("p1").unwrap();
        let expected = HostEvent::NewThreadFooterRetried { pane };
        let frame = PaneFrame::NewThreadFooterRetry;
        assert_events(vec![("a footer retry", frame, expected)]);
    }

    #[test]
    fn a_height_frame_becomes_the_height_its_pane_wants() {
        let pane = PaneId::new("p1").unwrap();
        let expected = HostEvent::HeightWanted { pane, height: 420 };
        let frame = PaneFrame::SetHeight { height: 420 };
        assert_events(vec![("a height frame", frame, expected)]);
    }

    #[test]
    fn a_file_page_s_document_frames_become_their_events() {
        let pane = PaneId::new("p1").unwrap();
        let cases: Vec<Case> = vec![
            (
                "a rich view's edit",
                PaneFrame::DocumentEdit {
                    text: "Title\n".into(),
                    revision: 2,
                },
                HostEvent::DocumentEdited {
                    pane: pane.clone(),
                    text: "Title\n".into(),
                    revision: 2,
                },
            ),
            (
                "a rich view's ask for the source",
                PaneFrame::DocumentShowSource,
                HostEvent::SourceRequested { pane: pane.clone() },
            ),
            (
                "a rich view's save",
                PaneFrame::DocumentSave,
                HostEvent::DocumentSaveRequested { pane },
            ),
        ];
        assert_events(cases);
    }

    #[test]
    fn toast_frames_become_their_events() {
        let pane = PaneId::new("p1").unwrap();
        let key = DisplayText::new("save").unwrap();
        let toast = protocol::PaneToast {
            key: key.clone(),
            tone: protocol::ToastTone::Error,
            title: DisplayText::new("Save the file").unwrap(),
            description: Some(DisplayText::new("disk full").unwrap()),
            pinned: false,
        };
        let cases: Vec<Case> = vec![
            (
                "a toast frame",
                PaneFrame::Toast(toast.clone()),
                HostEvent::ToastShown {
                    pane: pane.clone(),
                    toast,
                },
            ),
            (
                "a toast close frame",
                PaneFrame::ToastClose { key: key.clone() },
                HostEvent::ToastClosed { pane, key },
            ),
        ];
        assert_events(cases);
    }

    #[test]
    fn modal_frames_become_their_events() {
        let pane = PaneId::new("p1").unwrap();
        let title: PaneTitle = "Delete repository".parse().unwrap();
        let cases: Vec<Case> = vec![
            (
                "a modal title",
                PaneFrame::ModalSetTitle {
                    title: title.clone(),
                },
                HostEvent::TitleChanged {
                    pane: pane.clone(),
                    title,
                },
            ),
            (
                "a modal close",
                PaneFrame::ModalClose { result: None },
                HostEvent::ModalClosed { pane, result: None },
            ),
        ];
        assert_events(cases);
    }

    #[test]
    fn a_refused_open_becomes_its_event() {
        let title = DisplayText::new("File not found").unwrap();
        let message = DisplayText::new("src/a.ts").unwrap();
        let frame = PaneFrame::OpenRefused {
            title: Some(title.clone()),
            message: message.clone(),
        };
        let expected = HostEvent::OpenRefused {
            pane: PaneId::new("p1").unwrap(),
            title: Some(title),
            message,
        };
        assert_events(vec![("a refused open", frame, expected)]);
    }

    #[test]
    fn a_page_request_the_desktop_does_not_serve_yet_is_neither_an_event_nor_a_violation() {
        let asks = [
            PaneFrame::OpenFile {
                path: SpacePath::new("src/a.ts").unwrap(),
            },
            PaneFrame::OpenRow {
                folder_id: FolderId::new("f1").unwrap(),
            },
            PaneFrame::OpenThread {
                thread_id: ThreadId::new("t1").unwrap(),
            },
            PaneFrame::NewThread {
                folder_id: None,
                flow: None,
                text: None,
            },
            PaneFrame::OpenSettings,
        ];
        let mut f = started();
        for frame in asks.iter().cycle().take(20) {
            assert_eq!(post(&mut f, frame), [], "{frame:?}");
        }
        let title = PaneFrame::SetTitle {
            title: PaneTitle::new("still here").unwrap(),
        };
        assert_eq!(post(&mut f, &title).len(), 1, "the page was not failed");
    }

    #[test]
    fn stale_messages_from_a_pane_without_a_web_view_are_ignored() {
        let mut f = fixture();
        let panes = [instance("p1", "core.chat"), instance("p2", "core.chat")];
        f.sync(&panes, &["p1"], Some("p1"));
        let stale = IpcMessage {
            pane: PaneId::new("p2").unwrap(),
            text: "{}".into(),
        };
        assert!(f.ipc(stale).is_empty(), "p2 has no web view; ignored");
        assert_eq!(
            f.host.display(&PaneId::new("p2").unwrap()),
            PaneDisplay::Empty,
            "p2 untouched"
        );
    }

    #[test]
    fn the_pointer_report_becomes_a_hover_event() {
        let mut f = started();
        let report = IpcMessage {
            pane: PaneId::new("p1").unwrap(),
            text: r#"{"sdk":1,"kind":"shell.hover","hovered":true}"#.into(),
        };
        assert_eq!(
            f.ipc(report),
            [HostEvent::HoverChanged {
                pane: PaneId::new("p1").unwrap(),
                hovered: true
            }],
            "hover"
        );
    }
}
