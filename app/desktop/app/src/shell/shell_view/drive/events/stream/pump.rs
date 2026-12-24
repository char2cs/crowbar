use gpui::{Context, MouseMoveEvent, PlatformInput, Window, point, px};
use panehost::Inbound;
use protocol::PaneId;

use crate::panes::surface::content::setting::single_precision::single_precision;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn spawn_tasks(
        &self,
        queue: async_channel::Receiver<ShellRequest>,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let inbox = self.state.host().inbox();
        let menus = self.state.host().menu_asks();
        let phases = self.link.phases();
        let saves = self.state.save_reports();
        let notices = self.state.host().notices();
        cx.spawn_in(window, async move |this, cx| {
            drain(inbox, this, cx, Self::on_ipc::<Inbound>).await;
        })
        .detach();
        cx.spawn_in(window, async move |this, cx| {
            drain(phases, this, cx, Self::feed_startup).await;
        })
        .detach();
        cx.spawn_in(window, async move |this, cx| {
            drain(menus, this, cx, Self::pop_pane_menu).await;
        })
        .detach();
        cx.spawn_in(window, async move |this, cx| {
            drain(saves, this, cx, Self::on_save_report).await;
        })
        .detach();
        cx.spawn_in(window, async move |this, cx| {
            drain(notices, this, cx, Self::on_page_notice).await;
        })
        .detach();
        cx.spawn_in(window, async move |this, cx| {
            drain(queue, this, cx, Self::handle).await;
        })
        .detach();
    }

    pub(crate) fn on_ipc<M: Into<Inbound>>(
        &mut self,
        message: M,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let mut outcome = self.state.handle_ipc(message);
        let page_took_focus = !outcome.focused.is_empty();
        if page_took_focus {
            ui::Cover::press_outside(window, cx);
            window.focus(&self.focus, cx);
        }
        let pointer = outcome.pointer.take();
        self.serve_host_outcome(outcome, window, cx);
        self.replay_pointer(pointer, window, cx);
        if page_took_focus {
            self.state.apply_keyboard();
        }
    }

    fn replay_pointer(
        &self,
        pointer: Option<(PaneId, f64, f64)>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((pane, x, y)) = pointer else {
            return;
        };
        let Some(position) = self.window_point(&pane, (x, y), cx) else {
            return;
        };
        let moved = MouseMoveEvent {
            position,
            pressed_button: None,
            modifiers: window.modifiers(),
        };
        window.dispatch_event(PlatformInput::MouseMove(moved), cx);
    }

    pub(crate) fn window_point(
        &self,
        pane: &PaneId,
        (x, y): (f64, f64),
        cx: &mut Context<'_, Self>,
    ) -> Option<gpui::Point<gpui::Pixels>> {
        let (_, area) = self.pane_area.placement?;
        let visible = self.shown_panes(area, cx);
        let origin = visible.iter().find(|shown| &shown.pane == pane)?;
        Some(point(
            px(single_precision(origin.page.x + x)),
            px(single_precision(origin.page.y + y)),
        ))
    }

    pub(crate) fn feed_known_phases(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let phases = self.link.phases();
        while let Ok(input) = phases.try_recv() {
            self.feed_startup(input, window, cx);
        }
    }

    fn feed_startup(
        &mut self,
        input: startup::Input,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.track_daemon(&input, cx);
        if input == startup::Input::Ready {
            self.data.dial_local();
        }
        self.startup.update(cx, |gate, cx| gate.apply(input, cx));
    }

    fn handle(
        &mut self,
        request: ShellRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            ShellRequest::Sidebar(command) => self.on_sidebar_command(&command, window, cx),
            ShellRequest::Startup(command) => self.on_startup_command(command, cx),
            ShellRequest::DataChanged => {
                self.on_data_changed(cx);
                self.close_gone_modal(window, cx);
            },
            ShellRequest::Outcome(outcome) => self.on_data_outcome(outcome, window, cx),
            ShellRequest::Closing(choice) => self.choose_closing(choice, window, cx),
            ShellRequest::ReloadDiscarding(pane) => {
                self.source.native().editors().reload(&pane, cx);
            },
            ShellRequest::SelectProject(slot) => self.select_project(slot, cx),
            ShellRequest::ResumeClosing => self.resume_closing(window, cx),
            ShellRequest::NameNextUntitled => self.name_next_untitled(window, cx),
            ShellRequest::SaveAbandoned(pane) => self.on_save_abandoned(&pane, window, cx),
            ShellRequest::KeymapChanged => self.on_keymap_changed(window, cx),
            ShellRequest::SettingsWebviewMoved => self.sync(cx),
            ShellRequest::AppearanceChanged => self.apply_appearance(cx),
            ShellRequest::PaneSettingsChanged => self.push_pane_settings(),
            ShellRequest::ExtensionSettings(extension) => {
                self.show_extension_settings(&extension, window, cx);
            },
            ShellRequest::IdeMenuChoice { chat, action } => {
                self.choose_in_ide_menu((&chat, action), window, cx);
            },
            ShellRequest::Browse { pane, event } => self.browse(&pane, event, (window, cx)),
            ShellRequest::Agent(command) => self.run_agent(&command, cx),
            ShellRequest::Command(command) => self.run_shell_command(command, window, cx),
            ShellRequest::Terminal { pane, event } => self.on_terminal((&pane, event), window, cx),
            ShellRequest::TerminalSession { pane, report } => {
                self.on_terminal_session((&pane, report), cx);
            },
            ShellRequest::Link { pane, url, choice } => self.choose_link((&pane, url, choice), cx),
            ShellRequest::Contextual(command) => self.run_contextual(command, window, cx),
            ShellRequest::Document(request) => self.on_document(request, window, cx),
            ShellRequest::FirstRun(event) => self.on_oobe(event, window, cx),
        }
    }

    pub(crate) fn on_sidebar_command(
        &mut self,
        command: &sidebar::Command,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.following_focus(cx, |this, cx| {
            this.perform_sidebar_command(command, window, cx);
        });
    }

    fn perform_sidebar_command(
        &mut self,
        command: &sidebar::Command,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        use crate::shell::shell_view::panel::navigation::sidebar::panel::sidebar_action::{
            SidebarAction, action_for,
        };
        match action_for(command) {
            Ok(SidebarAction::Open(type_id, params)) => {
                self.open_from_sidebar((type_id, params), cx);
            },
            Ok(SidebarAction::EnterFolder(folder)) => self.enter_folder(&folder, cx),
            Ok(SidebarAction::OpenSettings) => self.show_settings(window, cx),
            Ok(SidebarAction::EditTheme) => self.toggle_theme_popover(window, cx),
            Ok(SidebarAction::ReopenClosedTab) => self.reopen_closed_tab(cx),
            Ok(SidebarAction::SetSidebarSide(side)) => self.set_sidebar_side(side, cx),
            Ok(SidebarAction::OpenHosts) => self.show_hosts_page(window, cx),
            Ok(SidebarAction::AddHost) => {
                self.show_hosts_page(window, cx);
                self.show_pairing(window, cx);
            },
            Ok(SidebarAction::OpenFile(path)) => self.open_workspace_file(&path, cx),
            Ok(SidebarAction::PreviewFile(path)) => self.preview_workspace_file(&path, cx),
            Ok(SidebarAction::OwnerDirectory(ask)) => self.show_folder_import(ask, window, cx),
            Ok(SidebarAction::ChooseSpaceFolder(host)) => self.choose_space_folder(&host, cx),
            Ok(SidebarAction::Reveal(path)) => self.reveal_workspace_path(&path),
            Ok(SidebarAction::SetFileTreeFlag { key, on }) => {
                self.write_setting((key, settings::Value::Bool(on)), cx);
            },
            Ok(SidebarAction::NewThread(project)) => self.new_thread(&project, window, cx),
            Ok(SidebarAction::RowItem) => self.run_row_item(command, (window, cx)),
            Ok(SidebarAction::Unserved) => self.perform_file_action(command, window, cx),
            Err(error) => tracing::warn!(%error, "a sidebar command was invalid"),
        }
    }

    pub(crate) fn open_from_sidebar(
        &mut self,
        (type_id, params): (protocol::PaneTypeId, protocol::Params),
        cx: &mut Context<'_, Self>,
    ) {
        self.follow_opened((&type_id, &params), None);
        self.state.open_view(type_id, params);
        self.refresh(cx);
    }
}

type Step<V, T> = fn(&mut V, T, &mut Window, &mut Context<'_, V>);

pub(crate) async fn drain<V: 'static, T>(
    source: async_channel::Receiver<T>,
    this: gpui::WeakEntity<V>,
    cx: &mut gpui::AsyncWindowContext,
    step: Step<V, T>,
) {
    while stepped(&source, &this, cx, step).await {}
}

async fn stepped<V: 'static, T>(
    source: &async_channel::Receiver<T>,
    this: &gpui::WeakEntity<V>,
    cx: &mut gpui::AsyncWindowContext,
    step: Step<V, T>,
) -> bool {
    let Ok(item) = source.recv().await else {
        return false;
    };
    cx.update(|window, cx| this.update(cx, |view, cx| step(view, item, window, cx)))
        .flatten()
        .is_ok()
}

#[cfg(test)]
mod tests {
    use daemonapi::FakeDaemon;
    use gpui::{AppContext as _, IntoElement, Render, TestAppContext};

    use super::*;
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, open_shell_to, open_started_shell, own_keyboard_by_page,
    };
    use crate::shell::shell_view::test_support::{listed, shown_and_focused, view_of};

    const DIAL_TURNS: usize = 1000;

    #[derive(Default)]
    struct Collector {
        seen: Vec<u8>,
        windows: Vec<gpui::WindowId>,
    }

    struct Reader(gpui::Entity<Collector>);

    impl Render for Reader {
        fn render(
            &mut self,
            _: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            self.0.read(cx);
            gpui::Empty
        }
    }

    impl Render for Collector {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            gpui::Empty
        }
    }

    fn collect(
        view: &mut Collector,
        item: u8,
        window: &mut Window,
        _: &mut Context<'_, Collector>,
    ) {
        view.seen.push(item);
        view.windows.push(window.window_handle().window_id());
    }

    fn feed(
        opened: &mut Opened,
        input: startup::Input,
    ) {
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.feed_startup(input, window, cx);
            });
    }

    #[gpui::test]
    fn a_restart_or_a_wedge_is_a_toast_and_leaves_the_running_shell_uncovered(
        cx: &mut TestAppContext
    ) {
        let mut opened = crate::shell::shell_view::test_support::open_shell(cx);
        let shown = |opened: &mut Opened| {
            opened.window.run_until_parked();
            opened
                .shell
                .read_with(&opened.window, |shell, cx| shell.notices.read(cx).len())
        };
        for input in [
            startup::Input::Restarted,
            startup::Input::Unavailable(startup::Outage::Unresponsive),
        ] {
            let before = shown(&mut opened);
            feed(&mut opened, input.clone());
            assert_eq!(shown(&mut opened), before + 1, "{input:?} is a toast");
            let covered = opened
                .shell
                .read_with(&opened.window, |shell, cx| shell.startup.read(cx).covers());
            assert!(!covered, "{input:?}");
        }
    }

    async fn dial_turns() {
        for _ in 0..DIAL_TURNS {
            tokio::task::yield_now().await;
        }
    }

    fn dials(
        opened: &Opened,
        daemon: &FakeDaemon,
    ) -> usize {
        opened.streams.block_on(dial_turns());
        daemon.seen().len()
    }

    #[gpui::test]
    fn an_engine_that_becomes_ready_is_dialled_at_once(cx: &mut TestAppContext) {
        let daemon = FakeDaemon::shared();
        let (mut opened, _) = open_shell_to(cx, &daemon);
        let refused = dials(&opened, &daemon);
        feed(&mut opened, startup::Input::Ready);
        assert!(dials(&opened, &daemon) > refused);
    }

    #[gpui::test]
    fn add_host_opens_the_hosts_page_with_the_pairing_dialog(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_sidebar_command(&sidebar::Command::AddHost, window, cx);
        });
        opened.window.run_until_parked();
        let hosts = opened.window.debug_bounds("settings-page-hosts");
        assert!(hosts.is_some(), "settings is on Hosts");
        let pairing = shell.read_with(&opened.window, |shell, _| shell.pairing.is_some());
        assert!(pairing, "the pairing dialog is up");
    }

    #[gpui::test]
    async fn drain_hands_every_item_to_the_view_in_order_and_ends_with_the_channel(
        cx: &mut TestAppContext
    ) {
        let (view, cx) = cx.add_window_view(|_, _| Collector::default());
        let (sender, receiver) = async_channel::unbounded();
        for item in [3, 1, 2] {
            sender.try_send(item).unwrap();
        }
        drop(sender);
        let weak = view.downgrade();
        let task = cx.update(|window, cx| {
            window.spawn(cx, async move |cx| drain(receiver, weak, cx, collect).await)
        });
        task.await;
        let seen = view.read_with(cx, |view, _| view.seen.clone());
        assert_eq!(seen, [3, 1, 2]);
    }

    fn two_chats_side_by_side(cx: &mut TestAppContext) -> (Opened, Vec<PaneId>) {
        let mut opened = listed(cx);
        let panes = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_chat((SPACE, "t1"), "t1");
            shell.data.list_chat((SPACE, "t2"), "t2");
            shell.data.sync_projects();
            crate::system::test_support::open_chat(&mut shell.state, "t1");
            crate::system::test_support::open_chat_beside(&mut shell.state, "t2");
            shell.refresh(cx);
            shell.state.showing().map(layout::Tab::pane_ids)
        });
        opened.window.run_until_parked();
        (opened, panes.expect("a tab"))
    }

    fn focus_through_the_layout(
        opened: &mut Opened,
        pane: &PaneId,
    ) {
        let pane = pane.clone();
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![layout::Command::FocusPane { pane }], cx);
        });
        own_keyboard_by_page(opened);
    }

    fn post_from_the_page(
        opened: &mut Opened,
        (pane, frame): (&PaneId, &str),
    ) {
        let message = panehost::IpcMessage {
            pane: pane.clone(),
            text: frame.to_owned(),
        };
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.on_ipc(message, window, cx);
            });
        opened.window.run_until_parked();
    }

    fn holder(opened: &mut Opened) -> (Option<PaneId>, Vec<PaneId>) {
        let tab = opened.shell.read_with(&opened.window, |shell, _| {
            shell.state.showing().cloned().expect("a tab")
        });
        let keyed = tab.pane_ids().into_iter();
        let keyed = keyed.filter(|pane| shown_and_focused(opened, pane).1);
        (tab.focused().cloned(), keyed.collect())
    }

    #[gpui::test]
    fn a_press_into_the_left_of_two_chats_moves_focus_and_the_keyboard_from_the_right(
        cx: &mut TestAppContext
    ) {
        let (mut opened, panes) = two_chats_side_by_side(cx);
        let [left, right] = [panes[0].clone(), panes[1].clone()];
        focus_through_the_layout(&mut opened, &right);
        let before = holder(&mut opened);
        post_from_the_page(&mut opened, (&left, r#"{"sdk":1,"kind":"shell.focus"}"#));
        assert_eq!(
            (before, holder(&mut opened)),
            (
                (Some(right.clone()), vec![right]),
                (Some(left.clone()), vec![left])
            )
        );
    }

    #[gpui::test]
    fn a_pointer_move_over_a_page_moves_the_window_pointer_over_the_same_spot(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let pane = opened.pane.clone();
        let view = view_of(&mut opened, &pane);
        let moved = webview::PageEvent::PointerMoved { x: 3.5, y: 120.0 };
        opened.mock.simulate_page(view, moved).unwrap();
        opened.window.run_until_parked();
        let position = opened.window.update(|window, _| window.mouse_position());
        assert_eq!(
            position,
            point(px(303.5), px(160.0)),
            "page point plus origin"
        );
    }

    fn open_reader(
        read: gpui::Entity<Collector>,
        cx: &mut gpui::App,
    ) -> gpui::WindowHandle<Reader> {
        let options = gpui::WindowOptions::default();
        cx.open_window(options, |_, cx| cx.new(|_| Reader(read)))
            .unwrap()
    }

    #[gpui::test]
    async fn drain_steps_in_the_window_it_runs_in_though_another_window_drew_the_view_last(
        cx: &mut TestAppContext
    ) {
        let (view, cx) = cx.add_window_view(|_, _| Collector::default());
        let own = cx.update(|window, _| window.window_handle().window_id());
        let read = view.clone();
        let other = cx.update(|_, cx| open_reader(read, cx));
        other.update(cx, |_, window, _| window.refresh()).unwrap();
        cx.run_until_parked();
        let (sender, receiver) = async_channel::unbounded();
        sender.try_send(1).unwrap();
        drop(sender);
        let weak = view.downgrade();
        let task = cx.update(|window, cx| {
            window.spawn(cx, async move |cx| drain(receiver, weak, cx, collect).await)
        });
        task.await;
        let windows = view.read_with(cx, |view, _| view.windows.clone());
        assert_eq!(
            windows,
            [own],
            "a float window drawing a view does not move its tasks"
        );
    }
}
