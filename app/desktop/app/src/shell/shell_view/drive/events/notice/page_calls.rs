use std::collections::BTreeMap;
use std::rc::Rc;

use gpui::{Context, Window};
use panehost::{ExtensionEvent, HostEvent};
use protocol::{EventName, ExtensionId, ExtensionStatus, HostId, PaneId, SpaceId, StatusKind};
use store::extensions::PageCall;

use crate::shell::shell_state::bridge::host::event::outcome::Outcome;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn serve_host_outcome(
        &mut self,
        mut outcome: Outcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.show_pane_toasts(std::mem::take(&mut outcome.toasts), cx);
        self.serve_pane_modal(std::mem::take(&mut outcome.modal), window, cx);
        self.apply_outcome(outcome, cx);
    }

    pub(super) fn post_page_calls(
        &self,
        asked: Vec<HostEvent>,
    ) {
        for event in asked {
            self.post_page_call(event);
        }
    }

    fn post_page_call(
        &self,
        asked: HostEvent,
    ) {
        let HostEvent::PageRequested {
            pane,
            id,
            extension,
            method,
            params,
            thread,
            folder,
        } = asked
        else {
            return;
        };
        let tab_space = self.space_of_page(&pane);
        let call = PageCall {
            extension: extension.as_str().to_owned(),
            action: method.as_str().to_owned(),
            values: Some(params).filter(|values| !values.is_null()),
            thread,
            folder,
            pane: pane.as_str().to_owned(),
            request: id,
        };
        self.data.run_page_action(&tab_space, call);
    }

    fn space_of_page(
        &self,
        pane: &PaneId,
    ) -> String {
        let held = self.state.tab_space_of(pane);
        if !held.is_empty() {
            return held.to_owned();
        }
        let seat = self.seat_of_pane(pane);
        if self.state.host().is_panel(pane) {
            return self.thread_space_of(seat);
        }
        self.space_of_seat(seat)
    }

    pub(crate) fn serve_extension_outcome(
        &mut self,
        outcome: store::Outcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            store::Outcome::PageAnswered {
                pane,
                request,
                result,
            } => {
                let answered = self.state.answer_page(&pane, request, result);
                self.serve_host_outcome(answered, window, cx);
            },
            store::Outcome::ExtensionsChanged(host) => self.show_extension_status(&host, cx),
            store::Outcome::HostBack(host) => {
                self.state.computer_back(&host);
                self.refresh(cx);
            },
            store::Outcome::NeedsApproval { extension, message } => {
                self.ask_approval((extension, message), window, cx);
            },
            store::Outcome::Footer {
                pane,
                space,
                contributors,
            } => self.relay_footer((&pane, &space), &contributors),
            attached @ store::Outcome::Attach { .. } => self.attach_followed(attached),
            heard => self.deliver_heard(heard),
        }
    }

    fn deliver_heard(
        &self,
        outcome: store::Outcome,
    ) {
        let store::Outcome::ExtensionEvent {
            extension,
            space,
            name,
            payload,
            ..
        } = outcome
        else {
            return;
        };
        let named = (ExtensionId::new(extension), EventName::new(name));
        let (Ok(extension_id), Ok(name)) = named else {
            tracing::warn!("an extension event names no extension or event");
            return;
        };
        self.state.deliver_extension_event(ExtensionEvent {
            extension_id,
            space_id: SpaceId::new(space).ok(),
            name,
            payload,
        });
    }

    fn show_extension_status(
        &mut self,
        host: &HostId,
        cx: &mut Context<'_, Self>,
    ) {
        let data = Rc::clone(&self.data);
        let panels = self.panel_spaces();
        let reaches = |pane: &PaneId, space: &str| {
            let held = Some(space).filter(|space| !space.is_empty());
            let space = held.or_else(|| panels.get(pane).map(String::as_str));
            let served = space.and_then(|space| data.project_host(space));
            served.as_deref() == Some(host.as_str())
        };
        for status in self.data.page_statuses(host) {
            self.state.show_extension_status(&status, &reaches);
        }
        self.refresh(cx);
    }

    pub(crate) fn halt_mounted(
        &mut self,
        mounted: &[PaneId],
    ) {
        for pane in mounted {
            self.apply_to_page(pane, |status| status.status() != StatusKind::Running);
        }
    }

    pub(crate) fn follow_panel_status(&mut self) {
        for panel in self.panel_spaces().into_keys() {
            self.apply_to_page(&panel, |_| true);
        }
    }

    fn panel_spaces(&self) -> BTreeMap<PaneId, String> {
        let panels = self.state.host().panel_ids();
        panels
            .filter(|panel| self.state.tab_space_of(panel).is_empty())
            .map(|panel| (panel.clone(), self.space_of_page(panel)))
            .collect()
    }

    fn apply_to_page(
        &mut self,
        pane: &PaneId,
        wanted: fn(&ExtensionStatus) -> bool,
    ) {
        let host = self.host_of_space(&self.space_of_page(pane));
        let statuses = host.map_or_else(Vec::new, |host| self.data.page_statuses(&host));
        let only = |other: &PaneId, _: &str| other == pane;
        for status in statuses.into_iter().filter(wanted) {
            self.state.show_extension_status(&status, &only);
        }
    }

    pub(crate) fn host_of_space(
        &self,
        space: &str,
    ) -> Option<HostId> {
        let named = Some(space.to_owned()).filter(|space| !space.is_empty());
        let space = named.or_else(|| self.data.active_project())?;
        HostId::new(self.data.project_host(&space)?).ok()
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::FakeDaemon;
    use gpui::TestAppContext;
    use panehost::panes_showing;
    use protocol::{
        MethodName, PaneFrame, PaneTypeId, RequestId, RpcOutcome, RpcResponse, ShellFrame,
    };
    use serde_json::{Value, json};
    use store::extensions::HostExtensionSet;
    use webview::Call;

    use super::*;
    use crate::shell::shell_state::seat::Seat;
    use crate::shell::shell_view::pips::test_support::{
        Popped, act_in, float, float_at, panel_of, popped,
    };
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, open_shell_to, panes_of, pictured, review_command, run_extension, switch_to,
        tell_shell,
    };
    use crate::shell::shell_view::test_support::{tab_of, with_changes_panel};
    use crate::system::test_support::{GIT_REVIEW, local};

    const ACTION: &str = "/v1/ext/git/action";
    const CHANGED: &str = "git.review-changed";
    const PANELS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","sidebars":["#,
        r#"{"id":"changes","title":"Changes","icon":"git-branch","entry":"ui/changes.html"}]}]}"#,
    );

    type Open = fn(&mut TestAppContext) -> Page;

    struct Page {
        opened: Opened,
        pane: PaneId,
        daemon: Arc<FakeDaemon>,
        extensions: Arc<HostExtensionSet>,
    }

    fn page(cx: &mut TestAppContext) -> Page {
        let mut page = loading_page(cx);
        let register = PaneFrame::Register {
            type_id: PaneTypeId::new(GIT_REVIEW).unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        tell_shell(&mut page.opened, (&page.pane, register));
        page
    }

    fn loading_page(cx: &mut TestAppContext) -> Page {
        let daemon = FakeDaemon::shared();
        daemon.ok("POST", ACTION, r#"{"value":"{\"n\":1}"}"#);
        daemon.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[]}"#,
        );
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let (mut opened, extensions) = open_shell_to(cx, &daemon);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE]);
        });
        run_extension(&mut opened, &review_command());
        let pane = review_of(&opened);
        Page {
            opened,
            pane,
            daemon,
            extensions,
        }
    }

    fn drive(page: &mut Page) {
        let sent = page.opened.streams.spawn(async {});
        page.opened.streams.block_on(sent).unwrap();
        page.opened.window.run_until_parked();
    }

    fn frames(page: &Page) -> Vec<String> {
        let calls = page.opened.mock.calls().into_iter();
        let evals = calls.filter_map(|call| match call {
            Call::Eval { script, .. } => Some(script.replace("\\\"", "\"")),
            _ => None,
        });
        evals.collect()
    }

    fn told(
        page: &Page,
        frame: &ShellFrame,
    ) -> usize {
        let text = protocol::encode(frame).unwrap();
        frames(page)
            .iter()
            .filter(|sent| sent.contains(&text))
            .count()
    }

    #[gpui::test]
    fn a_request_from_a_git_page_posts_once_as_the_page_and_is_answered(cx: &mut TestAppContext) {
        let mut page = page(cx);
        let request = PaneFrame::Request {
            id: RequestId::new(3),
            method: MethodName::new("git.status").unwrap(),
            params: json!({"path": "a"}),
        };
        let pane = page.pane.clone();
        tell_shell(&mut page.opened, (&pane, request));
        drive(&mut page);
        let posted: Vec<Value> = page
            .daemon
            .seen()
            .into_iter()
            .filter(|seen| seen.method == "POST" && seen.path == ACTION)
            .filter_map(|seen| seen.body)
            .collect();
        assert_eq!(posted.len(), 1, "one post");
        assert_eq!(posted[0]["origin"], "page");
        assert_eq!(posted[0]["spaceId"], SPACE);
        assert_eq!(posted[0]["values"], json!({"path": "a"}));
        let answered = RpcResponse::new(RequestId::new(3), RpcOutcome::Ok(json!({"n": 1})));
        assert_eq!(told(&page, &ShellFrame::Response(answered)), 1);
    }

    fn heard(page: &mut Page) {
        let event = store::Outcome::ExtensionEvent {
            host: "local".into(),
            extension: "git".into(),
            space: SPACE.into(),
            name: CHANGED.into(),
            payload: json!({"n": 1}),
        };
        let shell = page.opened.shell.clone();
        shell.update_in(&mut page.opened.window, |shell, window, cx| {
            shell.on_data_outcome(event, window, cx);
        });
    }

    fn events(page: &Page) -> usize {
        let marker = format!(r#""name":"{CHANGED}""#);
        frames(page)
            .iter()
            .filter(|sent| sent.contains(&marker))
            .count()
    }

    #[gpui::test]
    fn an_event_reaches_only_a_page_that_subscribed_to_it(cx: &mut TestAppContext) {
        let mut page = page(cx);
        heard(&mut page);
        let before = events(&page);
        let subscribe = PaneFrame::Subscribe {
            id: RequestId::new(1),
            event: EventName::new(CHANGED).unwrap(),
        };
        let pane = page.pane.clone();
        tell_shell(&mut page.opened, (&pane, subscribe));
        heard(&mut page);
        assert_eq!((before, events(&page)), (0, 1));
    }

    fn record(
        page: &mut Page,
        host: &HostId,
        (desired, state): (&str, &str),
    ) {
        let records = format!(
            r#"{{"extensions":[{{"id":"git","desired":"{desired}","state":"{state}"}}],"safeMode":{{"active":false,"blamed":[]}}}}"#
        );
        page.daemon.ok("GET", "/v1/extensions", &records);
        let followed = page.extensions.on(host);
        page.opened.streams.block_on(followed.connect()).unwrap();
        page.opened.window.run_until_parked();
    }

    fn display(page: &Page) -> panehost::PaneDisplay {
        let shell = &page.opened.shell;
        shell.read_with(&page.opened.window, |shell, _| {
            shell.state.host().display(&page.pane)
        })
    }

    #[gpui::test]
    fn a_disabled_record_shows_in_its_page_until_a_running_one_recovers_it(
        cx: &mut TestAppContext
    ) {
        let mut page = page(cx);
        record(&mut page, &local(), ("disabled", "off"));
        let off = panehost::PaneDisplay::Error {
            message: "extension Disabled".into(),
        };
        assert_eq!(display(&page), off);
        record(&mut page, &local(), ("enabled", "running"));
        assert_eq!(display(&page), panehost::PaneDisplay::Web);
    }

    #[gpui::test]
    fn a_disabled_extension_of_a_remote_host_leaves_the_local_page_alone(cx: &mut TestAppContext) {
        let mut page = page(cx);
        page.opened
            .shell
            .update(&mut page.opened.window, |shell, _| {
                shell.data.pair_host("h1", &[]);
            });
        let remote = HostId::new("h1").unwrap();
        record(&mut page, &remote, ("disabled", "off"));
        assert_eq!(display(&page), panehost::PaneDisplay::Web);
    }

    fn open_page(
        page: &mut Page,
        id: &str,
        type_id: &str,
    ) -> PaneId {
        let pane = PaneId::new(id).unwrap();
        let register = PaneFrame::Register {
            type_id: PaneTypeId::new(type_id).unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        tell_shell(&mut page.opened, (&pane, register));
        pane
    }

    fn shown_on(
        page: &Page,
        pane: &PaneId,
    ) -> panehost::PaneDisplay {
        let shell = &page.opened.shell;
        shell.read_with(&page.opened.window, |shell, _| {
            shell.state.host().display(pane)
        })
    }

    fn off() -> panehost::PaneDisplay {
        panehost::PaneDisplay::Error {
            message: "extension Disabled".into(),
        }
    }

    fn close_review(page: &mut Page) {
        let pane = page.pane.clone();
        let shell = page.opened.shell.clone();
        shell.update(&mut page.opened.window, |shell, cx| {
            shell.apply_guarded(vec![layout::Command::ClosePane { pane }], cx);
        });
    }

    fn review_of(opened: &Opened) -> PaneId {
        let read = |shell: &ShellView, _: &gpui::App| panes_of(shell, GIT_REVIEW);
        let panes = opened.shell.read_with(&opened.window, read);
        panes.into_iter().next().expect("a review tab")
    }

    #[gpui::test]
    fn a_page_opened_after_its_extension_went_off_shows_that_too(cx: &mut TestAppContext) {
        let mut page = page(cx);
        record(&mut page, &local(), ("disabled", "off"));
        close_review(&mut page);
        run_extension(&mut page.opened, &review_command());
        let reopened = review_of(&page.opened);
        assert_ne!(reopened, page.pane, "a new page");
        let reopened = open_page(&mut page, reopened.as_str(), GIT_REVIEW);
        assert_eq!(shown_on(&page, &reopened), off());
    }

    fn open_changes(page: &mut Page) -> PaneId {
        let shell = page.opened.shell.clone();
        shell.update(&mut page.opened.window, |shell, cx| {
            shell.data.list_chat((SPACE, "t1"), "t1");
            shell.data.sync_projects();
            shell.on_data_changed(cx);
            shell.refresh(cx);
            let panel = sidebar::ExtensionPanel::new("git", "changes");
            let mode = sidebar::Mode::Extension(panel);
            shell
                .sidebar
                .update(cx, |sidebar, cx| sidebar.choose_mode(mode, cx));
        });
        page.opened.window.run_until_parked();
        pictured(&mut page.opened);
        shell.update(&mut page.opened.window, ShellView::refresh);
        page.opened.window.run_until_parked();
        open_page(page, "sidebar:git.changes", "ext.git.changes")
    }

    #[gpui::test]
    fn the_sidebar_panel_follows_the_active_space_though_the_shown_tab_stays(
        cx: &mut TestAppContext
    ) {
        let mut page = page(cx);
        page.daemon
            .ok("GET", "/v1/extensions/contributions", PANELS);
        record(&mut page, &local(), ("enabled", "running"));
        let panel = open_changes(&mut page);
        record(&mut page, &local(), ("disabled", "off"));
        page.opened
            .shell
            .update(&mut page.opened.window, |shell, _| {
                shell.data.list_projects(&[SPACE, "p2"]);
                shell.data.pair_host("h1", &["r1"]);
            });
        let remote = HostId::new("h1").unwrap();
        record(&mut page, &remote, ("enabled", "running"));
        switch_to(&mut page.opened, "p2");
        assert_eq!(shown_on(&page, &panel), off(), "the local host's record");
        switch_to(&mut page.opened, "r1");
        assert_ne!(shown_on(&page, &panel), off(), "no tab before or after");
    }

    #[gpui::test]
    fn the_sidebar_panel_stands_as_the_host_of_the_shown_space_does(cx: &mut TestAppContext) {
        let mut page = page(cx);
        page.daemon
            .ok("GET", "/v1/extensions/contributions", PANELS);
        record(&mut page, &local(), ("enabled", "running"));
        let panel = open_changes(&mut page);
        assert_eq!(shown_on(&page, &panel), panehost::PaneDisplay::Web);
        record(&mut page, &local(), ("disabled", "off"));
        assert_eq!(shown_on(&page, &panel), off());
        page.opened
            .shell
            .update(&mut page.opened.window, |shell, _| {
                shell.data.pair_host("h1", &["r1"]);
            });
        let remote = HostId::new("h1").unwrap();
        record(&mut page, &remote, ("enabled", "running"));
        switch_to(&mut page.opened, "r1");
        assert_ne!(shown_on(&page, &panel), off(), "not this host's record");
        switch_to(&mut page.opened, SPACE);
        assert_eq!(shown_on(&page, &panel), off());
    }

    fn choose_changes(
        (shell, tab): (&mut ShellView, layout::TabId),
        window: &mut Window,
        cx: &mut Context<'_, ShellView>,
    ) {
        let sidebar = shell.sidebar_of(Seat::Pinned(tab)).clone();
        sidebar.update(cx, |sidebar, cx| {
            let panel = sidebar::ExtensionPanel::new("git", "changes");
            sidebar.choose_mode(sidebar::Mode::Extension(panel), cx);
            sidebar.toggle(window, cx);
        });
    }

    #[gpui::test]
    fn a_floating_panel_s_page_stands_in_its_window_s_space(cx: &mut TestAppContext) {
        let (mut opened, panel) = with_changes_panel(cx);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE, "p2"]);
        });
        let tab = tab_of(&mut opened, "t1");
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        pip.simulate_resize(gpui::size(gpui::px(1200.0), gpui::px(800.0)));
        let shell = opened.shell.clone();
        shell.update_in(&mut pip, |shell, window, cx| {
            choose_changes((shell, tab), window, cx);
        });
        pip.run_until_parked();
        switch_to(&mut opened, "p2");
        let space = opened.shell.read_with(&opened.window, |shell, _| {
            shell.space_of_page(&panel_of(&panel, tab))
        });
        assert_eq!(space, SPACE);
    }

    const REMOTE_PIP: webview::ParentWindow = webview::ParentWindow::X11(11);

    fn state_on(
        popped: &mut Popped,
        host: &HostId,
        (desired, state): (&str, &str),
    ) {
        let records = format!(
            r#"{{"extensions":[{{"id":"git","desired":"{desired}","state":"{state}"}}],"safeMode":{{"active":false,"blamed":[]}}}}"#
        );
        popped.daemon.ok("GET", "/v1/extensions", &records);
        let followed = popped.extensions.on(host);
        popped.opened.streams.block_on(followed.connect()).unwrap();
        popped.opened.window.run_until_parked();
    }

    fn popped_from_a_remote_space(popped: &mut Popped) -> PaneId {
        popped
            .opened
            .shell
            .update(&mut popped.opened.window, |shell, cx| {
                shell.data.pair_host("h1", &["r1"]);
                shell.data.list_chat(("r1", "t9"), "t9");
                shell.data.sync_projects();
                shell.on_data_changed(cx);
                crate::system::test_support::open_chat(&mut shell.state, "t9");
                shell.refresh(cx);
            });
        popped.opened.window.run_until_parked();
        let tab = tab_of(&mut popped.opened, "t9");
        popped.pip = float_at(&mut popped.opened, (tab, REMOTE_PIP));
        popped.use_window();
        popped
            .pip
            .simulate_resize(gpui::size(gpui::px(1200.0), gpui::px(800.0)));
        popped.choose_changes(Seat::Pinned(tab));
        let panel = panel_of(&PaneId::new("sidebar:git.changes").unwrap(), tab);
        let register = PaneFrame::Register {
            type_id: PaneTypeId::new("ext.git.changes").unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        tell_shell(&mut popped.opened, (&panel, register));
        panel
    }

    #[gpui::test]
    fn a_popped_out_panel_stands_as_the_host_of_its_thread_s_space_does(cx: &mut TestAppContext) {
        let mut popped = popped(cx, PANELS);
        let remote = HostId::new("h1").unwrap();
        let panel = popped_from_a_remote_space(&mut popped);
        popped.use_main_window();
        state_on(&mut popped, &remote, ("disabled", "off"));
        assert_eq!(display_of(&popped, &panel), off(), "its own host went off");
        popped
            .opened
            .shell
            .update(&mut popped.opened.window, |shell, _| {
                shell.data.list_projects(&[SPACE, "p2"]);
            });
        switch_to(&mut popped.opened, "p2");
        assert_eq!(
            display_of(&popped, &panel),
            off(),
            "the main window's space does not speak for it"
        );
        state_on(&mut popped, &remote, ("enabled", "running"));
        state_on(&mut popped, &local(), ("disabled", "off"));
        assert_ne!(display_of(&popped, &panel), off(), "nor does its host");
    }

    fn display_of(
        popped: &Popped,
        pane: &PaneId,
    ) -> panehost::PaneDisplay {
        let shell = &popped.opened.shell;
        shell.read_with(&popped.opened.window, |shell, _| {
            shell.state.host().display(pane)
        })
    }

    fn focus_or_open(
        shell: &mut ShellView,
        (chat, tab): (&str, layout::TabId),
    ) {
        let layout = shell.state.layout();
        let held = panes_showing(layout, &[chat.to_owned()]).into_iter().next();
        if let Some(pane) = held {
            return shell.state.apply(vec![layout::Command::FocusPane { pane }]);
        }
        let target = layout.tab(tab).unwrap().pane_ids()[0].clone();
        let edge = layout::Edge::Right;
        let placement = layout::Placement { target, edge };
        shell.state.open_chat_at(chat, (tab, placement));
    }

    fn focus_chat_in_pip(
        popped: &mut Popped,
        chat: &str,
    ) {
        let shell = popped.opened.shell.clone();
        let tab = popped.floated;
        act_in(&shell, &mut popped.pip, |shell, _, cx| {
            focus_or_open(shell, (chat, tab));
            shell.refresh(cx);
        });
        popped.pip.run_until_parked();
        popped.opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_popped_out_panel_follows_the_host_of_the_chat_focused_in_its_tab(cx: &mut TestAppContext) {
        let mut popped = popped(cx, PANELS);
        popped
            .opened
            .shell
            .update(&mut popped.opened.window, |shell, cx| {
                shell.data.pair_host("h1", &["r1"]);
                shell.data.list_chat(("r1", "t9"), "t9");
                shell.data.sync_projects();
                shell.on_data_changed(cx);
            });
        popped.use_window();
        popped
            .pip
            .simulate_resize(gpui::size(gpui::px(1200.0), gpui::px(800.0)));
        let tab = popped.floated;
        popped.choose_changes(Seat::Pinned(tab));
        let panel = panel_of(&PaneId::new("sidebar:git.changes").unwrap(), tab);
        let register = PaneFrame::Register {
            type_id: PaneTypeId::new("ext.git.changes").unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        tell_shell(&mut popped.opened, (&panel, register));
        state_on(
            &mut popped,
            &HostId::new("h1").unwrap(),
            ("disabled", "off"),
        );
        assert_ne!(display_of(&popped, &panel), off(), "the local thread's");
        focus_chat_in_pip(&mut popped, "t9");
        assert_eq!(display_of(&popped, &panel), off(), "the remote thread's");
        focus_chat_in_pip(&mut popped, "t2");
        assert_ne!(
            display_of(&popped, &panel),
            off(),
            "back to the local thread's"
        );
    }

    fn loads_of_the_page(page: &Page) -> usize {
        let calls = page.opened.mock.calls().into_iter();
        let loads = calls.filter(
            |call| matches!(call, Call::Navigate { url, .. } if url.contains("/panes/ext/git/")),
        );
        loads.count()
    }

    fn come_back(page: &mut Page) {
        let shell = page.opened.shell.clone();
        shell.update_in(&mut page.opened.window, |shell, window, cx| {
            shell.on_data_outcome(store::Outcome::HostBack("local".into()), window, cx);
        });
    }

    #[gpui::test]
    fn a_page_that_never_came_up_loads_when_its_computer_is_back(cx: &mut TestAppContext) {
        let cases: [(Open, usize); 2] = [(loading_page, 1), (page, 0)];
        for (open, loaded_again) in cases {
            let mut page = open(cx);
            let before = loads_of_the_page(&page);
            come_back(&mut page);
            assert_eq!(loads_of_the_page(&page), before + loaded_again);
        }
    }
}
