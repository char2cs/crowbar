use std::rc::Rc;

use gpui::{AppContext as _, AsyncApp, Context, Entity, WeakEntity};
use store::LocalLink;
use supervisor::DaemonEvent;
use ui::{ToastContent, ToastLifetime};

pub(crate) use crate::daemon::backend::SHOW_DELAY;
use crate::daemon::backend::{
    BackendStatus, BackendWatch, ConnectionNotice, CrashPanel, NoticeAct, backend_status,
    reports_answer,
};
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::space::workspace::Workspace;

const CONNECTION_KEY: &str = "connection-indicator";
const CRASH_KEY: &str = "daemon-crash-panel";

impl ShellView {
    pub(crate) fn follow_backend(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let event = self.link.current_event();
        let link = self.data.local_link();
        if reports_answer(event.as_ref(), link) {
            self.link.heard_answer();
        }
        self.follow_daemon((event.as_ref(), link), cx);
    }

    fn follow_daemon(
        &mut self,
        (event, link): (Option<&DaemonEvent>, LocalLink),
        cx: &mut Context<'_, Self>,
    ) {
        if link == LocalLink::Live {
            self.startup
                .update(cx, |gate, cx| gate.apply(startup::Input::Ready, cx));
        }
        let status = backend_status(event, link);
        self.follow_crash(&status, cx);
        let recovery = self.data.local_recovery();
        let act = self.backend.connection.follow((status, recovery));
        if act != NoticeAct::Keep {
            self.backend.warning = None;
        }
        match act {
            NoticeAct::Keep | NoticeAct::Settle => {},
            NoticeAct::Dismiss => self.clear_keyed(CONNECTION_KEY, cx),
            NoticeAct::Renew(content, lifetime) => {
                self.clear_keyed(CONNECTION_KEY, cx);
                self.show_keyed(CONNECTION_KEY, (content, lifetime), cx);
            },
            NoticeAct::WarnLater => {
                self.backend.warning =
                    Some(cx.spawn(async move |this, cx| warn_later(this, cx).await));
            },
        }
        cx.notify();
    }

    pub(crate) fn follow_gate(
        &mut self,
        _: Entity<startup::View>,
        cx: &mut Context<'_, Self>,
    ) {
        self.withdraw_covered_save_as(cx);
        self.sync(cx);
        cx.notify();
    }

    pub(crate) fn follow_crash(
        &mut self,
        status: &BackendStatus,
        cx: &mut Context<'_, Self>,
    ) {
        let BackendStatus::CrashLoop(report) = status else {
            return self.drop_crash(cx);
        };
        if self.backend.crash.is_some() {
            return;
        }
        let link = Rc::clone(&self.link);
        let panel = cx.new(|_| CrashPanel::new(report.clone(), link));
        let toasts = cx.subscribe(&panel, |shell, _, toast: &ToastContent, cx| {
            shell.show_keyed(CRASH_KEY, (toast.clone(), ToastLifetime::Auto), cx);
        });
        self.backend.crash = Some((panel, toasts));
        self.withdraw_covered_save_as(cx);
        self.sync(cx);
    }

    fn drop_crash(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.backend.crash.take().is_some() {
            self.sync(cx);
        }
    }

    fn warn(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let warning = self.backend.connection.warn();
        self.show_keyed(CONNECTION_KEY, warning, cx);
    }
}

pub(crate) fn watching(workspace: Entity<Workspace>) -> BackendWatch {
    BackendWatch {
        connection: ConnectionNotice::default(),
        warning: None,
        crash: None,
        workspace,
    }
}

async fn warn_later(
    shell: WeakEntity<ShellView>,
    cx: &mut AsyncApp,
) {
    cx.background_executor().timer(SHOW_DELAY).await;
    if shell.update(cx, ShellView::warn).is_err() {
        tracing::debug!("the shell closed before its backend warning");
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{AppContext as _, TestAppContext};
    use store::LocalLink;
    use supervisor::DaemonEvent;

    use keymap::ShellCommand;
    use layout::{Command, Tab};
    use protocol::PaneId;
    use webview::Visibility;

    use crate::daemon::backend::{BackendStatus, CrashPanel};
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::drive::events::stream::backend::SHOW_DELAY;
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, open_shell, open_shell_unsettled, open_started_shell, pictured,
    };
    use crate::shell::shell_view::test_support::{
        composer, listed, register, view_of, visibility_of,
    };

    fn shown(opened: &mut Opened) -> usize {
        opened.window.run_until_parked();
        opened
            .shell
            .update(&mut opened.window, |shell, cx| shell.notices.read(cx).len())
    }

    #[gpui::test]
    fn a_lost_daemon_is_announced_only_once_it_has_stayed_lost_a_moment(cx: &mut TestAppContext) {
        let mut opened = open_shell_unsettled(cx);
        let before = shown(&mut opened);
        opened
            .shell
            .update(&mut opened.window, ShellView::follow_backend);
        assert_eq!(shown(&mut opened), before, "a blip shows nothing");
        opened.window.executor().advance_clock(SHOW_DELAY);
        assert_eq!(
            shown(&mut opened),
            before + 1,
            "Backend unavailable / Reconnecting…"
        );
    }

    fn covered_views(opened: &Opened) -> usize {
        let covers = |call: &&webview::Call| matches!(call, webview::Call::SetVisibility { visibility, .. } if *visibility == Visibility::Covered);
        opened.mock.calls().iter().filter(covers).count()
    }

    #[gpui::test]
    fn a_crash_loop_panel_is_drawn_in_the_window_over_the_covered_web_views(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let before = covered_views(&opened);
        opened.shell.update(&mut opened.window, |shell, cx| {
            let report = "The backend exited 4 times.".into();
            let panel = cx.new(|_| CrashPanel::new(report, Rc::clone(&shell.link)));
            let watched = cx.observe(&panel, |_, _, _| {});
            shell.backend.crash = Some((panel, watched));
            cx.notify();
        });
        let drawn = opened.window.debug_bounds("daemon-crash-panel");
        assert!(drawn.is_some(), "drawn in the window");
        let viewport = opened.window.update(|window, _| window.viewport_size());
        let dim = opened.window.debug_bounds("daemon-crash-dim").expect("dim");
        assert_eq!(dim.size, viewport, "the whole window is dimmed");
        pictured(&mut opened);
        assert_eq!(covered_views(&opened), before + 1, "the chat is covered");
    }

    fn visibility(
        opened: &mut Opened,
        pane: &PaneId,
    ) -> Option<Visibility> {
        let view = view_of(opened, pane);
        let calls = opened.mock.calls();
        let mut latest_first = calls.iter().rev();
        latest_first.find_map(|call| visibility_of(call, view))
    }

    fn with_modal(cx: &mut TestAppContext) -> (Opened, PaneId) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_shell_command(ShellCommand::NewTab, window, cx);
        });
        opened.window.run_until_parked();
        let (pane, _) = composer(&opened, SPACE).expect("the modal");
        register(&mut opened, &pane);
        (opened, pane)
    }

    fn crash(
        opened: &mut Opened,
        status: &BackendStatus,
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.follow_crash(status, cx);
            cx.notify();
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn the_crash_sheet_covers_the_new_thread_modal_s_page_until_it_goes(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        let looping = BackendStatus::CrashLoop("The backend exited 4 times.".into());
        crash(&mut opened, &looping);
        pictured(&mut opened);
        assert_eq!(
            visibility(&mut opened, &composing),
            Some(Visibility::Covered)
        );
        crash(&mut opened, &BackendStatus::Connected);
        assert_eq!(visibility(&mut opened, &composing), Some(Visibility::Shown));
    }

    #[gpui::test]
    fn a_startup_gate_covers_the_new_thread_modal_s_page(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            let halted = startup::Input::Halted(startup::HaltReport::new("disk full"));
            shell.startup.update(cx, |gate, cx| gate.apply(halted, cx));
        });
        opened.window.run_until_parked();
        pictured(&mut opened);
        assert_eq!(
            visibility(&mut opened, &composing),
            Some(Visibility::Covered)
        );
    }

    const REPORT: &str = "daemon reports pid 1 but the process we started is 2";

    fn told(
        opened: &mut Opened,
        (event, link): (&DaemonEvent, LocalLink),
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.follow_daemon((Some(event), link), cx);
            cx.notify();
        });
        opened.window.run_until_parked();
    }

    fn given_up(
        opened: &mut Opened,
        link: LocalLink,
    ) -> bool {
        let gave_up = DaemonEvent::GaveUp {
            report: REPORT.into(),
        };
        told(opened, (&gave_up, link));
        opened.window.debug_bounds("daemon-crash-panel").is_some()
    }

    fn logo(opened: &mut Opened) -> bool {
        opened.window.debug_bounds("startup-logo").is_some()
    }

    fn gated(
        cx: &mut TestAppContext,
        stage: startup::Input,
    ) -> Opened {
        let mut opened = open_shell_unsettled(cx);
        let gate = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.startup.clone());
        for input in [startup::Input::Restarted, stage] {
            gate.update(&mut opened.window, |gate, cx| gate.apply(input, cx));
        }
        opened.window.run_until_parked();
        opened
    }

    fn list_the_spaces(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&[SPACE]);
            shell.update_landing(cx);
        });
        opened.window.run_until_parked();
    }

    fn covered(opened: &Opened) -> bool {
        opened
            .shell
            .read_with(&opened.window, |shell, cx| shell.startup.read(cx).covers())
    }

    #[gpui::test]
    fn with_no_backend_to_reach_the_failure_sheet_and_its_actions_are_above_the_logo(
        cx: &mut TestAppContext
    ) {
        let mut opened = gated(cx, startup::Input::Starting);
        assert!(given_up(&mut opened, LocalLink::Lost), "the sheet");
        assert!(logo(&mut opened) && covered(&opened), "over the logo");
        let copy = opened.window.debug_bounds("crash-copy").expect("copy");
        let restart = opened.window.debug_bounds("crash-restart");
        assert!(restart.is_some(), "restart");
        let at = copy.center();
        opened.window.simulate_click(at, gpui::Modifiers::none());
        let copied = opened.window.read_from_clipboard();
        let copied = copied.and_then(|item| item.text());
        assert_eq!(copied.as_deref(), Some(REPORT), "above the logo");
    }

    #[gpui::test]
    fn a_backend_that_answers_opens_the_shell_with_no_failure_sheet(cx: &mut TestAppContext) {
        let step = startup::MigrationStep::new(2, "index chats", 2, 5);
        let upgrading = startup::Input::Migrating { step: Some(step) };
        for stage in [startup::Input::Starting, upgrading] {
            let mut opened = gated(cx, stage.clone());
            assert!(covered(&opened), "still waiting: {stage:?}");
            assert!(!given_up(&mut opened, LocalLink::Live), "{stage:?}");
            list_the_spaces(&mut opened);
            assert!(!covered(&opened), "the shell is shown: {stage:?}");
        }
    }

    #[gpui::test]
    fn a_backend_that_answers_after_the_give_up_takes_the_failure_sheet_away(
        cx: &mut TestAppContext
    ) {
        let mut opened = gated(cx, startup::Input::Starting);
        assert!(given_up(&mut opened, LocalLink::Lost), "mid-upgrade");
        assert!(!given_up(&mut opened, LocalLink::Live), "it serves now");
        list_the_spaces(&mut opened);
        assert!(!covered(&opened), "the shell is shown");
    }

    #[gpui::test]
    fn a_halted_start_stays_halted_whatever_answers(cx: &mut TestAppContext) {
        let halted = startup::Input::Halted(startup::HaltReport::new("disk full"));
        let mut opened = gated(cx, halted);
        given_up(&mut opened, LocalLink::Live);
        list_the_spaces(&mut opened);
        assert!(covered(&opened));
    }

    const RETRY_SLOT: &str = "projects-retry-slot";

    fn retry_slot(opened: &mut Opened) -> Option<gpui::Bounds<gpui::Pixels>> {
        opened.window.run_until_parked();
        opened.window.debug_bounds(RETRY_SLOT)
    }

    fn fail_projects(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.lose_projects_snapshot();
            shell.data.lose_projects_snapshot();
        });
        let load = opened
            .shell
            .update(&mut opened.window, |shell, _| shell.data.projects_load());
        assert_eq!(load, store::ProjectsLoad::Failed);
    }

    fn has_tabs(opened: &mut Opened) -> bool {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.tabs.read(cx).has_tabs()
        })
    }

    fn stage_bottom(opened: &mut Opened) -> Option<gpui::Pixels> {
        opened
            .window
            .debug_bounds("workspace-stage")
            .map(|stage| stage.bottom())
    }

    #[gpui::test]
    fn a_failed_projects_load_shows_the_landing_below_the_open_tabs(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        fail_projects(&mut opened);
        assert!(has_tabs(&mut opened));
        let slot = retry_slot(&mut opened);
        assert!(
            slot.is_some(),
            "develop's landing shows under restored panes"
        );
        let slot = slot.unwrap();
        let bottom = stage_bottom(&mut opened);
        assert!(
            bottom.is_some_and(|bottom| slot.top() >= bottom),
            "the panes give the landing the lower stage: {slot:?} under {bottom:?}"
        );
    }

    #[gpui::test]
    fn closing_the_last_tab_after_the_projects_failed_keeps_the_landing(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        fail_projects(&mut opened);
        opened.shell.update(&mut opened.window, |shell, cx| {
            let panes = shell.state.layout().tabs().iter().flat_map(Tab::pane_ids);
            let closes = panes.map(|pane| Command::ClosePane { pane }).collect();
            shell.apply_guarded(closes, cx);
        });
        assert!(!has_tabs(&mut opened), "the last tab closed");
        assert!(
            retry_slot(&mut opened).is_some(),
            "the empty stage lands on the failure"
        );
    }
}
