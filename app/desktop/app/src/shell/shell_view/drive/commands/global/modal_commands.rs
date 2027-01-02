mod closing;
mod following;

use gpui::{Context, Window};
use sidebar::{Command, RowId, Sink as _};
use store::extensions::{ModalOpening, RowOpening};

use crate::shell::dialogs::modal::modal_runner::{ModalRun, Waiting, attribution_of, page_of};
use crate::shell::dialogs::modal::modal_size::ModalSize;
use crate::shell::dialogs::modal::pane_modal::PaneModal;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::{Requests, send};
use crate::shell::shell_view::ShellView;

const NOT_RUN: &str = "Failed to run the item";

impl ShellView {
    pub(crate) fn run_row_item(
        &mut self,
        command: &Command,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        let Command::RunRowAction {
            row,
            extension,
            action,
        } = command
        else {
            return;
        };
        let opening = self
            .data
            .commands(store::Follower::MAIN)
            .row_opening((row, extension, action));
        match opening {
            Err(error) => {
                self.show_refusal(format!("Failed to run {action}"), error.to_string(), cx);
            },
            Ok(RowOpening::Call) => self.post_row_item(command, cx),
            Ok(RowOpening::Modal(opening)) => self.open_declared_modal(row, &opening, (window, cx)),
            Ok(RowOpening::NewThread(draft)) => self.open_new_thread(&draft, window, cx),
            Ok(RowOpening::IdeTab(tab)) => {
                self.run_follow_up(followed_tab(extension, tab), window, cx);
            },
            Ok(RowOpening::Sidebar(panel)) => {
                let panel = sidebar::ExtensionPanel::new(extension.clone(), panel);
                self.run_follow_up(store::Outcome::ShowPanel(panel), window, cx);
            },
            Ok(RowOpening::Held) => self.hold_row_item((row, extension, action), cx),
        }
    }

    fn post_row_item(
        &mut self,
        command: &Command,
        cx: &mut Context<'_, Self>,
    ) {
        if let Err(error) = self
            .data
            .commands(store::Follower::MAIN)
            .dispatch(command.clone())
        {
            self.show_refusal(NOT_RUN.to_owned(), error.to_string(), cx);
        }
    }

    fn hold_row_item(
        &mut self,
        (row, extension, action): (&RowId, &str, &str),
        cx: &mut Context<'_, Self>,
    ) {
        let held = Command::RunHeldRowAction {
            row: row.clone(),
            extension: extension.to_owned(),
            action: action.to_owned(),
        };
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.hold_then(row, &held, cx));
    }

    fn open_declared_modal(
        &mut self,
        row: &RowId,
        opening: &ModalOpening,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        if opening.when.is_none() {
            self.show_modal_run(row, opening, (window, cx));
            return;
        }
        let waiting = Waiting {
            row: row.clone(),
            opening: opening.clone(),
        };
        let held = waiting.held_command();
        self.modal_runner.wait(waiting);
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.hold_then(row, &held, cx));
    }

    pub(crate) fn ask_approval(
        &self,
        (extension, message): (String, String),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let open = ui::AlertButton::new("Open Settings", ui::AlertRole::Accept);
        let request = ui::AlertRequest::confirm("Needs approval", message, "OK", open);
        let answer = ui::NativeAlert::ask(request, window, cx);
        let requests = self.requests.clone();
        cx.foreground_executor()
            .spawn(settings_when_chosen(answer, requests, extension))
            .detach();
    }

    pub(crate) fn row_kept(
        &mut self,
        row: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.modal_runner.take(row);
        self.restore_held_row(row, cx);
    }

    pub(crate) fn removal_refused(
        &mut self,
        row: &RowId,
        reason: String,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        let held = self.sidebar.read(cx).held_run(row);
        let opens = self.modal_runner.take(row).filter(|waiting| {
            held.as_ref() == Some(&waiting.held_command())
                && waiting.refused_for_its_reason(&reason)
        });
        match opens {
            Some(waiting) => self.show_modal_run(row, &waiting.opening, (window, cx)),
            None => self
                .sidebar
                .update(cx, |sidebar, cx| sidebar.removal_refused(row, reason, cx)),
        }
    }

    fn show_modal_run(
        &mut self,
        row: &RowId,
        opening: &ModalOpening,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        self.hold_under_modal(row, opening, cx);
        let page = page_of(opening);
        let Ok(pane) = page.pane_id() else {
            self.restore_held_row(row, cx);
            return;
        };
        let size = ModalSize::from_decl(&opening.modal.size);
        let modal = PaneModal::new(pane, attribution_of(opening), &opening.modal.title, size)
            .hosting(page)
            .running(ModalRun::of(row, opening));
        if !self.show_pane_modal(modal, window, cx) {
            self.restore_held_row(row, cx);
        }
    }

    fn hold_under_modal(
        &mut self,
        row: &RowId,
        opening: &ModalOpening,
        cx: &mut Context<'_, Self>,
    ) {
        if !opening.holds {
            return;
        }
        let waiting = Waiting {
            row: row.clone(),
            opening: opening.clone(),
        };
        let held = waiting.held_command();
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.hold_for_modal(row, &held, cx));
    }

    fn restore_held_row(
        &mut self,
        row: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.restore_held(row, cx));
    }
}

async fn settings_when_chosen(
    answer: gpui::Task<Option<usize>>,
    requests: Requests,
    extension: String,
) {
    if answer.await == Some(ui::AlertRequest::GO) {
        send(&requests, ShellRequest::ExtensionSettings(extension));
    }
}

fn followed_tab(
    extension: &str,
    tab: String,
) -> store::Outcome {
    store::Outcome::OpenIdeTab {
        extension: extension.to_owned(),
        tab,
        params: Vec::new(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use panehost::HostEvent;
    use protocol::{ModalResult, PaneFrame, PaneId, PaneTitle};
    use store::extensions::ModalOpening;

    use std::cell::RefCell;
    use std::rc::Rc;
    use std::sync::Arc;
    use std::time::Duration;

    use daemonapi::FakeDaemon;
    use sidebar::RemovalTray;

    use super::*;
    use crate::panes::surface::content::setting::settings_lookup::is_settings;
    use crate::shell::dialogs::modal::modal_runner::test_support::opening;
    use crate::shell::shell_view::test_support::{
        Opened, PLACED, SPACE, listed, open_shell_to, panes_of, run, tell_shell,
    };
    use crate::system::test_support::GIT_REVIEW;

    pub(super) fn open(
        opened: &mut Opened,
        opening: &ModalOpening,
    ) {
        seeded(opened, &records("enabled", "running"));
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.show_modal_run(&RowId::from("f"), opening, (window, cx));
        });
        opened.window.run_until_parked();
    }

    pub(super) fn open_pane(opened: &Opened) -> Option<PaneId> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.pane_modal_pane(cx).cloned()
        })
    }

    pub(super) fn page() -> PaneId {
        PaneId::new("modal:git.discard").unwrap()
    }

    pub(super) fn page_says(
        opened: &mut Opened,
        (pane, result): (&PaneId, Option<ModalResult>),
    ) {
        let event = HostEvent::ModalClosed {
            pane: pane.clone(),
            result,
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.serve_pane_modal(vec![event], window, cx);
        });
        opened.window.run_until_parked();
    }

    fn heading(opened: &Opened) -> Option<String> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            let (modal, _) = shell.pane_modal.as_ref()?;
            Some(modal.read(cx).heading_text())
        })
    }

    fn named_by_its_page(opened: &mut Opened) {
        let register = PaneFrame::Register {
            type_id: protocol::PaneTypeId::new("ext.git.discard").unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        tell_shell(opened, (&page(), register));
        let title = PaneTitle::new("Discard feature/a").unwrap();
        tell_shell(opened, (&page(), PaneFrame::SetTitle { title }));
    }

    #[gpui::test]
    fn a_dialog_s_page_and_its_title_end_with_the_dialog(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
        let before = opened.mock.live_views().len();
        open(&mut opened, &opening(None, None));
        named_by_its_page(&mut opened);
        assert_eq!(heading(&opened).as_deref(), Some("Discard feature/a"));
        assert_eq!(opened.mock.live_views().len(), before + 1, "one page");
        page_says(&mut opened, (&page(), None));
        assert_eq!(opened.mock.live_views().len(), before, "destroyed");
        open(&mut opened, &opening(None, None));
        assert_eq!(heading(&opened).as_deref(), Some("Discard"));
        assert_eq!(opened.mock.live_views().len(), before + 1, "a new one");
    }

    #[gpui::test]
    fn a_declared_modal_opens_its_page_in_the_native_card(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        open(&mut opened, &opening(None, None));
        assert_eq!(open_pane(&opened), Some(page()));
        open(&mut opened, &opening(None, None));
        assert_eq!(open_pane(&opened), Some(page()), "one modal per window");
    }

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","modals":["#,
        r#"{"id":"discard","title":"Discard","entry":"ui/discard.html","size":"small","params":["folder"]}],"#,
        r#""actions":["#,
        r#"{"id":"git.discard","surface":"row","placement":"hover","hold":true,"opens":{"modal":"discard","onClose":"git.discard-done"}},"#,
        r#"{"id":"git.risky","surface":"row","placement":"hover","hold":true,"opens":{"modal":"discard","onClose":"git.discard-done","when":"work-at-risk"}},"#,
        r#"{"id":"git.move","surface":"row","placement":"menu","opens":{"modal":"discard","onClose":"git.move"}},"#,
        r#"{"id":"git.import","surface":"row","placement":"hover","opens":{"newThread":{"mode":"import"}}},"#,
        r#"{"id":"git.clone","surface":"row","placement":"hover","opens":{"newThread":{"mode":"clone"}}},"#,
        r#"{"id":"git.plain","surface":"row","placement":"hover"},"#,
        r#"{"id":"git.review","surface":"row","placement":"hover","opens":{"ideTab":"review"}},"#,
        r#"{"id":"git.changes","surface":"row","placement":"hover","opens":{"sidebar":"changes"}},"#,
        r#"{"id":"git.prune","surface":"row","placement":"hover","hold":true}"#,
        r#"],"sidebars":[{"id":"changes","title":"Changes","icon":"git-branch","entry":"ui/changes.html"}]}]}"#,
    );

    pub(super) fn records(
        desired: &str,
        state: &str,
    ) -> String {
        format!(
            r#"{{"extensions":[{{"id":"git","desired":"{desired}","state":"{state}"}}],"safeMode":{{"active":false,"blamed":[]}}}}"#
        )
    }

    pub(super) fn seeded(
        opened: &mut Opened,
        records: &str,
    ) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell
                .data
                .list_extension_folder((SPACE, "f"), (CONTRIBUTIONS, records));
            shell.sidebar.update(cx, sidebarview::Sidebar::data_changed);
        });
    }

    pub(super) fn click_item(
        opened: &mut Opened,
        action: &str,
    ) {
        let command = Command::RunRowAction {
            row: RowId::from("f"),
            extension: "git".into(),
            action: action.into(),
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_row_item(&command, (window, cx));
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn an_item_that_declares_no_modal_and_a_refused_new_thread_open_none(cx: &mut TestAppContext) {
        for action in ["git.plain", "git.clone", "git.unknown"] {
            let mut opened = listed(cx);
            seeded(&mut opened, &records("enabled", "running"));
            click_item(&mut opened, action);
            assert_eq!(open_pane(&opened), None, "{action}");
        }
    }

    pub(super) fn sidebar_mode(opened: &Opened) -> sidebar::Mode {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.sidebar.read(cx).preferences().mode
        })
    }

    pub(super) fn in_a_chat(cx: &mut TestAppContext) -> Opened {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_chat((SPACE, "t1"), "t1");
            shell.data.sync_projects();
            crate::system::test_support::open_chat(&mut shell.state, "t1");
            shell.refresh(cx);
        });
        seeded(&mut opened, &records("enabled", "running"));
        opened.window.run_until_parked();
        opened
    }

    #[gpui::test]
    fn an_item_that_opens_a_tab_opens_it(cx: &mut TestAppContext) {
        let mut opened = in_a_chat(cx);
        let before = toasts(&opened);
        click_item(&mut opened, "git.review");
        opened.shell.read_with(&opened.window, |shell, _| {
            assert_eq!(panes_of(shell, GIT_REVIEW).len(), 1);
        });
        assert_eq!(toasts(&opened), before);
    }

    #[gpui::test]
    fn an_item_that_opens_a_panel_switches_the_sidebar_to_it(cx: &mut TestAppContext) {
        let mut opened = in_a_chat(cx);
        let before = toasts(&opened);
        click_item(&mut opened, "git.changes");
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        assert_eq!(sidebar_mode(&opened), sidebar::Mode::Extension(panel));
        assert_eq!(toasts(&opened), before);
    }

    fn outcome(
        opened: &mut Opened,
        outcome: store::Outcome,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(outcome, window, cx);
        });
        opened.window.run_until_parked();
    }

    type Asked = Rc<RefCell<Vec<ui::AlertRequest>>>;

    fn answering(
        cx: &mut TestAppContext,
        pressed: usize,
    ) -> Asked {
        let asked = Asked::default();
        let heard = Rc::clone(&asked);
        let ask: ui::AskAlert = Rc::new(move |request, _, _| {
            heard.borrow_mut().push(request);
            gpui::Task::ready(Some(pressed))
        });
        cx.update(|cx| cx.set_global(ui::NativeAlert::new(ask)));
        asked
    }

    fn wanting_approval() -> store::Outcome {
        store::Outcome::NeedsApproval {
            extension: "git".to_owned(),
            message: "git may not do that yet".to_owned(),
        }
    }

    fn settings_panes(opened: &Opened) -> usize {
        opened.shell.read_with(&opened.window, |shell, _| {
            let layout = shell.state.layout();
            let panes = layout.tabs().iter().flat_map(layout::Tab::pane_ids);
            panes.filter(|pane| is_settings(layout, pane)).count()
        })
    }

    const ANSWERS: [(usize, usize); 2] = [(0, 0), (ui::AlertRequest::GO, 1)];

    #[gpui::test]
    fn the_approval_alert_opens_settings_only_when_asked_to(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        for (pressed, opens) in ANSWERS {
            let asked = answering(&mut opened.window.cx, pressed);
            outcome(&mut opened, wanting_approval());
            let request = asked.borrow().first().cloned().unwrap();
            let buttons: Vec<String> = request
                .buttons
                .iter()
                .map(|button| button.label.to_string())
                .collect();
            assert_eq!(request.title.as_deref(), Some("Needs approval"));
            assert_eq!(request.message.as_ref(), "git may not do that yet");
            assert_eq!(buttons, ["OK", "Open Settings"]);
            assert_eq!(settings_panes(&opened), opens, "button {pressed}");
        }
    }

    #[gpui::test]
    fn an_action_wanting_approval_brings_its_held_row_back_and_says_so(cx: &mut TestAppContext) {
        let asked = answering(cx, 0);
        let mut opened = listed(cx);
        seeded(&mut opened, &records("enabled", "running"));
        click_item(&mut opened, "git.prune");
        let before = toasts(&opened);
        outcome(&mut opened, store::Outcome::RowKept(RowId::from("f")));
        assert_eq!(held_run(&opened), None);
        assert_eq!(toasts(&opened), before, "nothing said by the row itself");
        outcome(&mut opened, wanting_approval());
        assert_eq!(asked.borrow().len(), 1);
        assert_eq!(toasts(&opened), before);
    }

    #[gpui::test]
    fn a_held_item_waits_as_a_held_run_before_it_runs(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        seeded(&mut opened, &records("enabled", "running"));
        let before = toasts(&opened);
        click_item(&mut opened, "git.prune");
        let held = Command::RunHeldRowAction {
            row: RowId::from("f"),
            extension: "git".into(),
            action: "git.prune".into(),
        };
        assert_eq!(held_run(&opened), Some(held));
        assert_eq!(open_pane(&opened), None);
        assert_eq!(toasts(&opened), before);
    }

    pub(super) fn posted_after(
        opened: &mut Opened,
        daemon: &FakeDaemon,
        waited: Duration,
    ) -> Vec<serde_json::Value> {
        opened.window.executor().advance_clock(waited);
        opened.window.run_until_parked();
        let sent = opened.streams.spawn(async {});
        opened.streams.block_on(sent).unwrap();
        let seen = daemon.seen().into_iter();
        seen.filter(|seen| seen.method == "POST")
            .filter_map(|seen| seen.body)
            .collect()
    }

    pub(super) fn clicked(
        cx: &mut TestAppContext,
        action: &str,
    ) -> (Opened, Arc<FakeDaemon>) {
        let daemon = FakeDaemon::shared();
        daemon.ok("POST", "/v1/ext/git/action", r#"{"value":""}"#);
        let (mut opened, _) = open_shell_to(cx, &daemon);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE]);
        });
        seeded(&mut opened, &records("enabled", "running"));
        click_item(&mut opened, action);
        (opened, daemon)
    }

    #[gpui::test]
    fn a_held_item_posts_once_with_both_consents_when_its_eight_seconds_run_out(
        cx: &mut TestAppContext
    ) {
        let (mut opened, daemon) = clicked(cx, "git.prune");
        let almost = RemovalTray::DRAIN.saturating_sub(Duration::from_millis(1));
        assert_eq!(RemovalTray::DRAIN, Duration::from_secs(8));
        assert_eq!(posted_after(&mut opened, &daemon, almost).len(), 0);
        assert!(held_run(&opened).is_some(), "the row still offers Keep");
        posted_after(&mut opened, &daemon, Duration::from_millis(1));
        let posted = posted_after(&mut opened, &daemon, RemovalTray::DRAIN);
        assert_eq!(posted.len(), 1, "{posted:?}");
        assert_eq!(posted[0]["consent"], "keep-work-at-risk");
        assert_eq!(posted[0]["resumeConsent"], "keep-work-at-risk");
    }

    #[gpui::test]
    fn a_held_item_that_is_kept_posts_nothing(cx: &mut TestAppContext) {
        let (mut opened, daemon) = clicked(cx, "git.prune");
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.restore_held_row(&RowId::from("f"), cx);
        });
        let posted = posted_after(&mut opened, &daemon, RemovalTray::DRAIN);
        assert_eq!((held_run(&opened), posted.len()), (None, 0));
    }

    fn refuse(
        opened: &mut Opened,
        reason: &str,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.removal_refused(&RowId::from("f"), reason.to_owned(), (window, cx));
        });
        opened.window.run_until_parked();
    }

    pub(super) fn held_run(opened: &Opened) -> Option<Command> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.sidebar.read(cx).held_run(&RowId::from("f"))
        })
    }

    pub(super) fn toasts(opened: &Opened) -> usize {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.sidebar.read(cx).toast_queue().read(cx).len()
        })
    }

    fn keep(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.restore_held_row(&RowId::from("f"), cx);
        });
    }

    fn hold_other_item(opened: &mut Opened) {
        let other = Command::RunHeldRowAction {
            row: RowId::from("f"),
            extension: "git".into(),
            action: "git.plain".into(),
        };
        let sidebar = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.sidebar.clone());
        sidebar.update(&mut opened.window, |sidebar, cx| {
            sidebar.hold_then(&RowId::from("f"), &other, cx);
        });
    }

    enum Step {
        Keep,
        HoldOther,
    }

    impl Step {
        fn run(
            &self,
            opened: &mut Opened,
        ) {
            match self {
                Self::Keep => keep(opened),
                Self::HoldOther => hold_other_item(opened),
            }
        }
    }

    fn saves_told(opened: &mut Opened) {
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.settings_backend().expect("the settings").flush();
        });
        opened.window.run_until_parked();
    }

    fn hold_risky_item(
        opened: &mut Opened,
        (name, steps): (&str, &[Step]),
    ) -> usize {
        seeded(opened, &records("enabled", "running"));
        saves_told(opened);
        let before = toasts(opened);
        click_item(opened, "git.risky");
        assert_eq!(open_pane(opened), None, "{name}: held first");
        assert!(held_run(opened).is_some(), "{name}: held");
        for step in steps {
            step.run(opened);
        }
        assert_eq!(toasts(opened), before, "{name}: nothing said yet");
        before
    }

    #[gpui::test]
    fn a_work_at_risk_item_holds_first_and_opens_its_modal_only_for_a_refusal_of_that_reason(
        cx: &mut TestAppContext
    ) {
        let risk = "work-at-risk: 2 files";
        let cases = [
            ("its reason", &[][..], risk, true, 0),
            ("another reason", &[][..], "the host is busy", false, 1),
            (
                "kept, then a stale refusal",
                &[Step::Keep][..],
                risk,
                false,
                1,
            ),
            (
                "kept, then another item held",
                &[Step::Keep, Step::HoldOther][..],
                risk,
                false,
                1,
            ),
        ];
        for (name, steps, reason, opens, shown) in cases {
            let mut opened = listed(cx);
            let before = hold_risky_item(&mut opened, (name, steps));
            refuse(&mut opened, reason);
            assert_eq!(open_pane(&opened).is_some(), opens, "{name}");
            assert_eq!(toasts(&opened) - before, shown, "{name}: toasts");
        }
    }

    fn sidebar_command(
        opened: &mut Opened,
        command: &Command,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_sidebar_command(command, window, cx);
        });
    }

    fn never_opens(
        opened: &mut Opened,
        what: &str,
    ) {
        opened.window.run_until_parked();
        assert_eq!(open_pane(opened), None, "{what}");
    }

    #[gpui::test]
    fn no_command_opens_a_modal_except_a_declared_row_item(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        seeded(&mut opened, &records("enabled", "running"));
        let held = Command::RunHeldRowAction {
            row: RowId::from("f"),
            extension: "git".into(),
            action: "git.discard".into(),
        };
        for command in [Command::OpenSettings, Command::EditTheme, held] {
            sidebar_command(&mut opened, &command);
            never_opens(&mut opened, &format!("{command:?}"));
        }
        for command in [
            ShellCommand::NewTab,
            ShellCommand::NewChat,
            ShellCommand::NewTerminal,
            ShellCommand::ToggleConsole,
        ] {
            run(&mut opened, command);
            never_opens(&mut opened, &format!("{command:?}"));
        }
    }

    #[gpui::test]
    fn neither_a_page_frame_nor_a_host_event_opens_a_modal(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        seeded(&mut opened, &records("enabled", "running"));
        let chat = opened.pane.clone();
        let title = PaneTitle::new("discard").unwrap();
        for frame in [
            PaneFrame::SetHeight { height: 420 },
            PaneFrame::SetTitle { title },
        ] {
            tell_shell(&mut opened, (&chat, frame));
            never_opens(&mut opened, "a page frame");
        }
        page_says(&mut opened, (&page(), None));
        never_opens(&mut opened, "a host event");
    }
}
