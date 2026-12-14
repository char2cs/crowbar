use layout::Layout;
use protocol::{
    ExtensionStatus, Lifecycle, PaneFrame, PaneId, PaneTypeId, Params, ShellFrame, StatusKind,
};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::context::setting_event;
use crate::pane_host::lifecycle::activation::{lifecycle_for, wanted_stage};
use crate::pane_host::lifecycle::modal_frames::modal_events;
use crate::pane_host::lifecycle::pane_phase::PanePhase;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::stage::Stage;
use crate::pane_host::reconcile::Keyboard;
use crate::pane_host::sidebar_panel::instance_of;
use crate::slot::HostEvent;

impl PaneHost {
    pub(crate) fn route_activation(
        &mut self,
        layout: &Layout,
    ) -> Result<()> {
        let focused = self.focused.as_ref();
        let changes: Vec<(PaneId, Stage)> = self
            .panes
            .iter()
            .filter(|(_, runtime)| runtime.is_visible())
            .map(|(id, runtime)| (id.clone(), wanted_stage(runtime, id, focused)))
            .filter(|(id, wanted)| self.needs_telling(id, *wanted, layout))
            .collect();
        changes
            .into_iter()
            .try_for_each(|(pane, stage)| self.set_activation(&pane, stage, layout))
    }

    fn needs_telling(
        &self,
        pane: &PaneId,
        wanted: Stage,
        layout: &Layout,
    ) -> bool {
        let behind =
            |runtime: &PaneRuntime| runtime.is_behind(instance_of(&self.panels, layout, pane));
        self.panes
            .get(pane)
            .is_some_and(|runtime| runtime.stage != wanted || behind(runtime))
    }

    pub(crate) fn set_activation(
        &mut self,
        pane: &PaneId,
        stage: Stage,
        layout: &Layout,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        runtime.stage = stage;
        let frame = runtime.lifecycle_frame(
            pane,
            lifecycle_for(stage),
            instance_of(&self.panels, layout, pane),
        );
        let slot = runtime.slot;
        self.send(pane, &frame)?;
        match (stage, slot.and_then(|id| self.pool.get(id))) {
            (Stage::Active, Some(slot)) if self.keyboard == Keyboard::Pane => {
                Ok(slot.handle.focus()?)
            },
            _ => Ok(()),
        }
    }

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
            PaneFrame::NewThreadFooterRetry => HostEvent::NewThreadFooterRetried { pane },
            PaneFrame::Open(open) => HostEvent::OpenRequested { from: pane, open },
            frame @ (PaneFrame::Request { .. }
            | PaneFrame::Subscribe { .. }
            | PaneFrame::PanelContext
            | PaneFrame::SlotAction { .. }) => return self.refuse_unserved(&pane, frame),
            PaneFrame::Unsubscribe { .. } => return Ok(Vec::new()),
            frame @ PaneFrame::SettingsSet { .. } => return Ok(setting_event(pane, frame)),
            PaneFrame::RunCommand { command } => HostEvent::CommandRequested { pane, command },
            PaneFrame::OpenExternal { url } => HostEvent::OpenExternal { url },
            PaneFrame::Reveal { path } => HostEvent::Reveal { path },
            PaneFrame::ReviewSetViewed { files, viewed } => HostEvent::ReviewViewedSet {
                pane,
                files,
                viewed,
            },
            PaneFrame::DocumentEdit { text } => HostEvent::DocumentEdited { pane, text },
            PaneFrame::DocumentShowSource => HostEvent::SourceRequested { pane },
            PaneFrame::DocumentSave => HostEvent::DocumentSaveRequested { pane },
            frame @ (PaneFrame::Toast(_)
            | PaneFrame::ToastClose { .. }
            | PaneFrame::OpenRefused { .. }
            | PaneFrame::ModalClose { .. }
            | PaneFrame::ModalSetTitle { .. }
            | PaneFrame::ModalSetBusy { .. }
            | PaneFrame::ModalHandlesDismiss
            | PaneFrame::ModalDismissAnswer { .. }) => return Ok(modal_events(pane, frame)),
        };
        Ok(vec![event])
    }

    fn registered(
        &mut self,
        pane: PaneId,
        type_id: &PaneTypeId,
        layout: &Layout,
    ) -> Result<Vec<HostEvent>> {
        self.on_register(&pane, type_id, layout)?;
        let mounted = self.panes.get(&pane).is_some_and(PaneRuntime::is_mounted);
        Ok(mounted
            .then_some(HostEvent::Mounted { pane })
            .into_iter()
            .collect())
    }

    fn page_keyed(
        &mut self,
        pane: PaneId,
        params: Params,
    ) -> HostEvent {
        if let Some(runtime) = self.panes.get_mut(&pane) {
            runtime.page_params = Some(params.clone());
        }
        HostEvent::ParamsChanged { pane, params }
    }

    fn on_register(
        &mut self,
        pane: &PaneId,
        type_id: &PaneTypeId,
        layout: &Layout,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        if &runtime.type_id != type_id {
            let message = format!(
                "page registered as {type_id} but was opened as {}",
                runtime.type_id
            );
            return self.fail(pane, message);
        }
        runtime.phase = PanePhase::Mounted;
        let mount = runtime.lifecycle_frame(
            pane,
            Lifecycle::Mount,
            instance_of(&self.panels, layout, pane),
        );
        runtime.discard_state = false;
        self.send(pane, &mount)?;
        self.send_context(pane)?;
        self.route_activation(layout)
    }

    fn send_context(
        &self,
        pane: &PaneId,
    ) -> Result<()> {
        if !self.keybindings.is_empty() {
            let bindings = self.keybindings.clone();
            self.send(pane, &ShellFrame::Keybindings { bindings })?;
        }
        if let Some(tokens) = self.theme.clone() {
            self.send(pane, &ShellFrame::Theme { tokens })?;
        }
        [
            self.breakpoints_context(),
            self.chat_zoom_context(),
            self.settings_context(),
            self.paired_hosts_context(),
        ]
        .into_iter()
        .flatten()
        .try_for_each(|frame| self.send(pane, &frame))
    }

    pub(crate) fn fail(
        &mut self,
        pane: &PaneId,
        message: String,
    ) -> Result<()> {
        self.halt(pane, PanePhase::Failed(message))
    }

    fn halt(
        &mut self,
        pane: &PaneId,
        phase: PanePhase,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        runtime.phase = phase;
        runtime.stage = Stage::Shown;
        self.refresh_native_visibility(pane)
    }

    pub(crate) fn apply_status(
        &mut self,
        pane: &PaneId,
        status: &ExtensionStatus,
        layout: &Layout,
    ) -> Result<()> {
        if self.panes.get(pane).is_some_and(PaneRuntime::is_mounted) {
            self.send(pane, &ShellFrame::ExtensionStatus(status.clone()))?;
        }
        match status.status() {
            StatusKind::Unavailable | StatusKind::Disabled => {
                let reason = status.reason().map_or_else(
                    || format!("extension {:?}", status.status()),
                    ToString::to_string,
                );
                self.fail(pane, reason)
            },
            StatusKind::NeedsApproval => {
                let reason = status.reason().map_or_else(
                    || "this extension needs approval in Settings".to_owned(),
                    ToString::to_string,
                );
                self.halt(pane, PanePhase::NeedsApproval(reason))
            },
            StatusKind::Running | StatusKind::Back => self.recover(pane, layout),
        }
    }

    fn recover(
        &mut self,
        pane: &PaneId,
        layout: &Layout,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        if !matches!(
            runtime.phase,
            PanePhase::Failed(_) | PanePhase::NeedsApproval(_)
        ) || runtime.slot.is_none()
        {
            return Ok(());
        }
        runtime.phase = PanePhase::Mounted;
        let mount = runtime.lifecycle_frame(pane, Lifecycle::Mount, layout.pane(pane));
        self.send(pane, &mount)?;
        self.refresh_native_visibility(pane)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{CommandId, DisplayText, ExtensionId, PaneFrame, PaneState, PaneTitle, encode};
    use serde_json::json;
    use webview::{Call, Visibility};

    use super::*;
    use crate::pane_host::reconcile::PaneDisplay;
    use crate::slot::IpcMessage;
    use crate::test_support::{
        Fixture, fixture, instance, last_lifecycle, lifecycle_events, register,
    };

    fn about(thread: &str) -> Params {
        Params::default().with("threadId", thread).unwrap()
    }

    #[test]
    fn a_pane_is_told_again_when_its_params_change_while_it_stays_active() {
        let mut f = fixture();
        let mut chat = instance("p1", "core.chat");
        f.sync(std::slice::from_ref(&chat), &["p1"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        chat.params = about("t2");
        f.sync(std::slice::from_ref(&chat), &["p1"], Some("p1"));
        assert_eq!(
            last_lifecycle(&f.mock),
            Some((Lifecycle::Activate, about("t2")))
        );
        f.sync(std::slice::from_ref(&chat), &["p1"], Some("p1"));
        let own = encode(&PaneFrame::SetParams {
            params: about("t3"),
        });
        f.ipc(IpcMessage {
            pane: PaneId::new("p1").unwrap(),
            text: own.unwrap(),
        });
        chat.params = about("t3");
        f.sync(std::slice::from_ref(&chat), &["p1"], Some("p1"));
        assert_eq!(
            lifecycle_events(&f.mock),
            [Lifecycle::Mount, Lifecycle::Activate, Lifecycle::Activate],
            "once for the shell's change, never for the page's own"
        );
    }

    #[test]
    fn a_page_takes_native_focus_on_activation_only_while_the_keyboard_is_the_pages() {
        let cases = [
            ("the pane holds the keyboard", Keyboard::Pane, true, false),
            ("the shell holds the keyboard", Keyboard::Shell, false, true),
        ];
        for (name, keyboard, focuses_page, returns_to_shell) in cases {
            let mut f = fixture();
            let panes = [instance("p1", "core.chat"), instance("p2", "core.chat")];
            f.sync(&panes, &["p1", "p2"], Some("p1"));
            register(&mut f, "p1", "core.chat");
            register(&mut f, "p2", "core.chat");
            let before = f.mock.calls().len();
            f.sync_with(&panes, &["p1", "p2"], (Some("p2"), keyboard));
            let calls = f.mock.calls();
            let after = calls.iter().skip(before);
            let focused = after.clone().any(|call| matches!(call, Call::Focus { .. }));
            let returned = after
                .clone()
                .any(|call| matches!(call, Call::FocusParent { .. }));
            assert_eq!(
                (focused, returned),
                (focuses_page, returns_to_shell),
                "{name}"
            );
        }
    }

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
            (
                "a viewed mark",
                PaneFrame::ReviewSetViewed {
                    files: vec![viewed_file()],
                    viewed: true,
                },
                HostEvent::ReviewViewedSet {
                    pane,
                    files: vec![viewed_file()],
                    viewed: true,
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
                },
                HostEvent::DocumentEdited {
                    pane: pane.clone(),
                    text: "Title\n".into(),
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

    fn viewed_file() -> protocol::ViewedFile {
        protocol::ViewedFile {
            path: "src/a.ts".into(),
            signature: "M||1|0".into(),
        }
    }

    #[test]
    fn a_page_that_registers_is_reported_mounted_and_one_of_the_wrong_type_is_not() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        let wrong = register(&mut f, "p1", "core.term");
        assert!(wrong.is_empty(), "{wrong:?}");
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        let pane = PaneId::new("p1").unwrap();
        assert_eq!(
            register(&mut f, "p1", "core.chat"),
            [HostEvent::Mounted { pane }]
        );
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
    fn a_page_that_registers_the_wrong_type_fails_inside_its_own_frame() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        register(&mut f, "p1", "core.term");
        assert!(
            matches!(
                f.host.display(&PaneId::new("p1").unwrap()),
                PaneDisplay::Error { .. }
            ),
            "error display"
        );
        assert!(
            matches!(
                f.mock.calls().last(),
                Some(Call::SetVisibility {
                    visibility: Visibility::Hidden,
                    ..
                })
            ),
            "web view hidden"
        );
        assert!(lifecycle_events(&f.mock).is_empty(), "never mounted");
    }

    #[test]
    fn extension_panes_get_their_own_web_view_kind_and_react_to_status() {
        let mut f = fixture();
        let review = instance("r", "ext.git.review");
        f.sync(&[review], &["r"], Some("r"));
        let git = ExtensionId::new("git").unwrap();
        register(&mut f, "r", "ext.git.review");
        let down = ExtensionStatus::new(
            git.clone(),
            StatusKind::Unavailable,
            Some(DisplayText::new("crashed").unwrap()),
        );
        f.host.extension_status(&down, &f.layout).unwrap();
        assert_eq!(
            f.host.display(&PaneId::new("r").unwrap()),
            PaneDisplay::Error {
                message: "crashed".into()
            },
            "error in frame"
        );
        let back = ExtensionStatus::new(git, StatusKind::Back, None);
        f.host.extension_status(&back, &f.layout).unwrap();
        assert_eq!(
            f.host.display(&PaneId::new("r").unwrap()),
            PaneDisplay::Web,
            "recovered"
        );
        let mounts = lifecycle_events(&f.mock)
            .iter()
            .filter(|e| **e == Lifecycle::Mount)
            .count();
        assert_eq!(mounts, 2, "mount re-sent with the saved state");
    }

    fn created_kinds(f: &Fixture) -> Vec<webview::Kind> {
        let calls = f.mock.calls().into_iter();
        calls
            .filter_map(|call| match call {
                Call::Create { kind, .. } => Some(kind),
                _ => None,
            })
            .collect()
    }

    #[test]
    fn an_extension_view_is_partitioned_by_its_host_extension_and_install() {
        let mut f = fixture();
        let git = ExtensionId::new("git").unwrap();
        let local = protocol::HostId::new("local").unwrap();
        f.host
            .installs
            .declare(&local, [(git.clone(), "i1".to_owned())]);
        f.sync(&[instance("r", "ext.git.review")], &["r"], Some("r"));
        let want = webview::Kind::Extension {
            host: local,
            extension: git,
            install: "i1".into(),
        };
        assert_eq!(created_kinds(&f), [want]);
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
