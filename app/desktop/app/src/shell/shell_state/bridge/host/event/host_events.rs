use std::path::Path;

use browser::PageUrl;
use panehost::{HostEvent, Inbound, LayoutSnapshot, PaneKinds, PaneWindow};
use protocol::PaneId;

use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::bridge::agent::page::page_document::page_document;
use crate::shell::shell_state::seat::FloatingWindows;
use layout::Command;

use crate::panes::surface::content::source::pane_toast_change::PaneToastChange;
use crate::shell::shell_state::bridge::host::event::event_commands::commands_for;
use crate::shell::shell_state::bridge::host::event::outcome::Outcome;

impl ShellState {
    pub(crate) fn sync(
        &mut self,
        (main, floating): (PaneWindow, FloatingWindows),
        kinds: &dyn PaneKinds,
    ) -> Outcome {
        let (key, others) = self.key_window(main.with_look(self.look.clone()), floating);
        let windows = std::iter::once(&key).chain(&others);
        self.keyboard
            .leave_unshown_panel(windows.flat_map(|window| window.visible.iter()));
        let spared = key.overlays.spared.as_ref();
        let focus = spared.or_else(|| self.showing().and_then(layout::Tab::focused));
        let focus = focus.cloned();
        let snapshot = others.into_iter().fold(
            LayoutSnapshot::from_layout(self.history.layout(), key),
            LayoutSnapshot::with_window,
        );
        let snapshot = snapshot
            .with_focus(focus)
            .with_keyboard(self.keyboard.held())
            .with_kinds(kinds);
        let report = self.host.sync(&snapshot);
        if let Some(error) = report.failure {
            tracing::error!(%error, "a pane could not be driven while syncing with the layout");
        }
        self.react(report.events)
    }

    pub(crate) fn apply_keyboard(&self) {
        if let Err(error) = self.host.apply_keyboard() {
            tracing::warn!(%error, "giving the keyboard back to its owner failed");
        }
    }

    pub(crate) fn handle_ipc(
        &mut self,
        message: impl Into<Inbound>,
    ) -> Outcome {
        match self.host.handle_ipc(message, self.history.layout()) {
            Ok(events) => self.react(events),
            Err(error) => {
                tracing::warn!(%error, "handling a pane message failed");
                Outcome::default()
            },
        }
    }

    pub(super) fn react(
        &mut self,
        events: Vec<HostEvent>,
    ) -> Outcome {
        self.run(commands_for(&events));
        let mut outcome = Outcome::default();
        for event in events {
            self.note(event, &mut outcome);
        }
        outcome
    }

    fn note(
        &mut self,
        event: HostEvent,
        outcome: &mut Outcome,
    ) {
        match event {
            HostEvent::TitleChanged { pane, title } => {
                self.titles.set(pane, title);
                outcome.titles_changed = true;
            },
            HostEvent::DirtyChanged { pane, dirty: true } => {
                self.mark_dirty(pane);
                outcome.dirty_changed = true;
            },
            HostEvent::DirtyChanged { pane, dirty: false } => {
                self.clear_dirty(&pane);
                outcome.dirty_changed = true;
            },
            HostEvent::OpenRequested { from, open } => {
                outcome.opens.extend(self.requested_open(&from, open));
            },
            HostEvent::CommandRequested { pane, command } => {
                outcome.commands.push((pane, command));
            },
            HostEvent::HoverChanged { pane, hovered } => outcome.hover.push((pane, hovered)),
            HostEvent::PageFocused { pane } => outcome.focused.push(pane),
            HostEvent::HeightWanted { pane, height } => outcome.heights.push((pane, height)),
            HostEvent::SettingRequested { key, value, .. } => outcome.settings.push((key, value)),
            HostEvent::OpenExternal { url } => log_failure(platform::open_external(url.as_str())),
            HostEvent::Reveal { path } => {
                log_failure(platform::reveal_in_file_manager(Path::new(path.as_str())));
            },
            HostEvent::ParamsChanged { .. } => outcome.titles_changed = true,
            HostEvent::StateChanged { .. } | HostEvent::StateDiscarded { .. } => {},
            HostEvent::BrowserPage { pane, update } => self.note_page(pane, update, outcome),
            HostEvent::PointerMoved { pane, x, y } => outcome.pointer = Some((pane, x, y)),
            HostEvent::FilesDropped { pane, paths } => outcome.dropped.push((pane, paths)),
            HostEvent::WindowCloseAsked { pane } => outcome.closes.push(pane),
            report => note_report(report, outcome),
        }
    }

    pub(crate) fn note_page(
        &mut self,
        pane: PaneId,
        update: browser::PageUpdate,
        outcome: &mut Outcome,
    ) {
        if reports_blank_page(&update) {
            return;
        }
        self.pages.apply(pane.clone(), update.clone());
        match update {
            browser::PageUpdate::Loading { url } => {
                self.replies.loading(pane.as_str());
                outcome.pages.push((pane.clone(), url.clone()));
                self.save_address(pane, &url);
            },
            browser::PageUpdate::Loaded { url } => {
                self.page_loaded(&pane, outcome);
                outcome.pages.push((pane.clone(), url.clone()));
                self.save_address(pane, &url);
            },
            browser::PageUpdate::Moved { url } => {
                outcome.pages.push((pane.clone(), url.clone()));
                self.save_address(pane, &url);
            },
            browser::PageUpdate::Title { title } => self.set_page_title(pane, title, outcome),
            browser::PageUpdate::AgentReply { id, answer } => {
                self.answer_from_page(&pane, &id, answer);
            },
            pick => outcome.picks.push((pane, pick)),
        }
    }

    fn page_loaded(
        &self,
        pane: &PaneId,
        outcome: &mut Outcome,
    ) {
        self.replies.loaded(pane.as_str(), &self.page_shown(pane));
        outcome.loaded.push(pane.clone());
    }

    fn set_page_title(
        &mut self,
        pane: PaneId,
        title: String,
        outcome: &mut Outcome,
    ) {
        let Ok(title) = protocol::PaneTitle::new(title) else {
            return;
        };
        self.titles.set(pane, title);
        outcome.titles_changed = true;
    }

    pub(crate) fn save_address(
        &mut self,
        pane: PaneId,
        url: &str,
    ) {
        let saved = serde_json::json!({ "url": url });
        if let Ok(state) = protocol::PaneState::new(saved) {
            self.apply(vec![Command::SetPaneState { pane, state }]);
        }
    }
}

fn reports_blank_page(update: &browser::PageUpdate) -> bool {
    matches!(
        update,
        browser::PageUpdate::Loading { url }
            | browser::PageUpdate::Loaded { url }
            | browser::PageUpdate::Moved { url }
            if PageUrl::is_blank(url)
    )
}

fn note_report(
    event: HostEvent,
    outcome: &mut Outcome,
) {
    if matches!(
        event,
        HostEvent::ModalClosed { .. }
            | HostEvent::ModalBusy { .. }
            | HostEvent::ModalNeedsApproval { .. }
            | HostEvent::ModalHandlesDismiss { .. }
            | HostEvent::ModalDismissAnswered { .. }
    ) {
        outcome.modal.push(event);
        return;
    }
    if matches!(event, HostEvent::PageRequested { .. }) {
        outcome.asked.push(event);
        return;
    }
    if let HostEvent::Mounted { pane } = event {
        outcome.mounted.push(pane);
        return;
    }
    let Some(event) = outcome.slots.note(event) else {
        return;
    };
    if let Some(request) = page_document(&event) {
        outcome.documents.push(request);
        return;
    }
    outcome.toasts.extend(PaneToastChange::of(event));
}

fn log_failure<E: std::fmt::Display>(served: Result<(), E>) {
    if let Err(error) = served {
        tracing::warn!(%error, "a pane's request could not be served");
    }
}

#[cfg(test)]
mod tests {
    use panehost::IpcMessage;
    use protocol::{PaneFrame, PaneState, PaneTitle, encode};
    use serde_json::json;
    use webview::{Call, ParentWindow};

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::chat_type;
    use crate::system::test_support::{shell_rig, synced_chat};

    #[test]
    fn a_chat_takes_the_keyboard_again_when_the_window_is_activated() {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let register = PaneFrame::Register {
            type_id: chat_type().unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        let text = encode(&register).unwrap();
        rig.shell.handle_ipc(IpcMessage { pane, text });
        let before = rig.mock.calls().len();
        rig.shell.apply_keyboard();
        let calls = rig.mock.calls();
        let focused = calls[before..]
            .iter()
            .any(|call| matches!(call, Call::Focus { .. }));
        assert!(focused, "{calls:?}");
    }

    #[test]
    fn a_pointer_move_over_a_page_is_reported_with_the_pane_and_point() {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let views = rig.mock.calls().into_iter();
        let mut created = views.filter_map(|call| match call {
            Call::Create { id, .. } => Some(id),
            _ => None,
        });
        let view = created.next().expect("the chat's view");
        let moved = webview::PageEvent::PointerMoved { x: 3.5, y: 120.0 };
        rig.mock.simulate_page(view, moved).unwrap();
        let inbound = rig.shell.host().inbox().try_recv().unwrap();
        let outcome = rig.shell.handle_ipc(inbound);
        assert_eq!(outcome.pointer, Some((pane, 3.5, 120.0)), "the latest move");
    }

    fn toasts_after(
        rig: &mut crate::system::test_support::ShellRig,
        pane: &PaneId,
        text: &str,
    ) -> Vec<PaneToastChange> {
        let message = IpcMessage {
            pane: pane.clone(),
            text: text.to_owned(),
        };
        rig.shell.handle_ipc(message).toasts
    }

    #[test]
    fn a_pane_toast_and_its_close_reach_the_toast_host() {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let frames = [
            r#"{"sdk":1,"kind":"shell.toast","key":"t1","tone":"error","title":"Save the file"}"#,
            r#"{"sdk":1,"kind":"shell.toastClose","key":"t1"}"#,
        ];
        let toasts: Vec<PaneToastChange> = frames
            .iter()
            .flat_map(|text| toasts_after(&mut rig, &pane, text))
            .collect();
        let key = protocol::DisplayText::new("t1").unwrap();
        let shown = protocol::PaneToast {
            key: key.clone(),
            tone: protocol::ToastTone::Error,
            title: protocol::DisplayText::new("Save the file").unwrap(),
            description: None,
            pinned: false,
        };
        assert_eq!(
            toasts,
            [
                PaneToastChange::Shown(pane.clone(), shown),
                PaneToastChange::Closed(pane, key)
            ]
        );
    }

    #[test]
    fn an_opened_chat_gets_a_web_view_in_the_window() {
        let mut rig = shell_rig();
        synced_chat(&mut rig);
        let calls = rig.mock.calls();
        let created = matches!(
            &calls[0],
            Call::Create {
                parent: ParentWindow::X11(9),
                ..
            }
        );
        assert!(created, "{calls:?}");
        let navigated = matches!(&calls[1], Call::Navigate { url, .. }
            if url.starts_with("crowbar://local/panes/core/chat/index.html"));
        assert!(navigated, "{calls:?}");
    }

    fn stored_after_sending(draft: &str) -> (PaneState, Option<PaneState>) {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let state = PaneState::new(json!({ "draft": draft })).unwrap();
        let sent = PaneFrame::SetState {
            state: state.clone(),
        };
        let text = encode(&sent).unwrap();
        rig.shell.handle_ipc(IpcMessage {
            pane: pane.clone(),
            text,
        });
        let stored = rig.shell.layout().pane(&pane).map(|p| p.state.clone());
        (state, stored)
    }

    #[test]
    fn pane_state_flows_into_the_layout() {
        let cases = ["hi", "hello again"];
        for draft in cases {
            let (sent, stored) = stored_after_sending(draft);
            assert_eq!(stored, Some(sent), "{draft}: the model owns the new state");
        }
    }

    #[test]
    fn a_page_title_is_kept_until_its_pane_closes() {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let text = encode(&PaneFrame::SetTitle {
            title: PaneTitle::new("Fix the build").unwrap(),
        })
        .unwrap();
        let outcome = rig.shell.handle_ipc(IpcMessage {
            pane: pane.clone(),
            text,
        });
        assert!(outcome.titles_changed, "the tab strip must refresh");
        let kept = rig.shell.titles().get(&pane).map(|t| t.to_string());
        assert_eq!(kept.as_deref(), Some("Fix the build"), "kept");
        rig.shell
            .apply(vec![Command::ClosePane { pane: pane.clone() }]);
        assert!(rig.shell.titles().get(&pane).is_none(), "forgotten");
    }

    #[test]
    fn a_mounted_page_reaches_the_outcome_with_its_pane() {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let register = PaneFrame::Register {
            type_id: chat_type().unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        let text = encode(&register).unwrap();
        let mounted = rig.shell.handle_ipc(IpcMessage {
            pane: pane.clone(),
            text,
        });
        assert_eq!(mounted.mounted, [pane]);
    }

    #[test]
    fn a_slot_action_from_a_page_reaches_the_outcome_with_its_pane() {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let text = r#"{"sdk":1,"kind":"slot.action","extensionId":"git","action":"git.branch-out-retry","params":{"branch":"feat/x"}}"#;
        let asked = rig.shell.handle_ipc(IpcMessage {
            pane: pane.clone(),
            text: text.to_owned(),
        });
        let action = store::extensions::SlotAction {
            extension: "git".to_owned(),
            action: "git.branch-out-retry".to_owned(),
            params: [("branch".to_owned(), "feat/x".to_owned())].into(),
        };
        assert_eq!(asked.slots.actions, [(pane, action)]);
    }
}
