use std::slice;

use gpui::{Context, Entity, MouseDownEvent, Subscription, Window};
use keymap::ShellCommand;
use layout::Command;
use layoutview::{LayoutEvent, LayoutView};
use sidebarview::Sidebar;
use ui::ToastKind;

use crate::panes::kinds::core_panes;
use crate::panes::tracking::close_guard::split_unsaved;
use crate::shell::dialogs::unsaved::close_request::CloseRequest;
use crate::shell::dialogs::unsaved::closing::Closing;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::assembly::built::Built;
use crate::shell::shell_view::assembly::workspace_event::WorkspaceEvent;
use crate::shell::window::notice_key::NoticeKey;
use crate::shell::window::pixels;

const WINDOW_CANNOT_HOST: &str = "This window cannot show panes: it is not an X11 window. Restart Crowbar under X11 or XWayland.";

impl ShellView {
    pub(crate) fn subscribe_children(
        built: &Built,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<Subscription> {
        vec![
            cx.subscribe_in(&built.workspace, window, |this, _, event, window, cx| {
                this.on_workspace(event, window, cx);
            }),
            cx.subscribe_in(&built.tabs, window, |this, _, event, window, cx| {
                this.on_tabs(event, window, cx);
            }),
            cx.subscribe_in(&built.layout, window, |this, _, event, window, cx| {
                this.on_layout(event, window, cx);
            }),
            cx.subscribe(&built.pane_area.frozen, |this, _, painted, cx| {
                this.on_page_painted(painted, cx);
            }),
            cx.subscribe(
                &built.sidebar,
                |this, source, event: &sidebarview::Event, cx| {
                    this.on_sidebar(source, event, cx);
                },
            ),
            cx.observe_window_activation(window, Self::on_gpui_activation),
            cx.observe_global_in::<ui::WindowActivity>(window, Self::on_window_activation),
            cx.observe_window_appearance(window, |this, window, cx| {
                this.follow_system_appearance(window.appearance(), cx);
            }),
            cx.on_app_quit(|this, _| this.close_before_quitting()),
            cx.on_focus_lost(window, |this, window, cx| window.focus(&this.focus, cx)),
            cx.observe_in(&built.sidebar, window, |this, _, window, cx| {
                this.follow_slide(cx);
                this.forward_bindings(window, cx);
            }),
            cx.observe_window_bounds(window, |this, window, cx| {
                this.pane_area.viewport = window.viewport_size();
                this.forward_bindings(window, cx);
            }),
        ]
    }

    pub(crate) fn on_shell_pressed(
        &mut self,
        _: &MouseDownEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.keyboard.press();
        self.sync(cx);
    }

    fn close_before_quitting(&mut self) -> impl Future<Output = ()> + use<> {
        self.state.close_web_views();
        async {}
    }

    fn on_workspace(
        &mut self,
        event: &WorkspaceEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let WorkspaceEvent::Measured(bounds) = event;
        match webview::ParentWindow::from_window(window) {
            Ok(parent) => {
                self.watch_scrolls(parent);
                self.state.set_window_width(ui::app_window_width(window));
                self.pane_area.placement = Some((parent, pixels::to_bounds(*bounds)));
                self.sync(cx);
            },
            Err(error) => {
                tracing::error!(%error, "the window cannot host web views");
                self.show_notice(
                    NoticeKey::Window,
                    (ToastKind::Error, WINDOW_CANNOT_HOST.into()),
                    cx,
                );
            },
        }
    }

    pub(crate) fn perform_tabs(
        &mut self,
        event: &viewtabs::Event,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            viewtabs::Event::Apply(commands) => self.apply_listed(commands, cx),
            viewtabs::Event::ToggleSidebar => {
                self.sidebar
                    .update(cx, |sidebar, cx| sidebar.toggle(window, cx));
            },
            viewtabs::Event::DragOut { tab, position } => self.layout.update(cx, |layout, cx| {
                layout.tab_dragged_over(*tab, *position, cx);
            }),
            viewtabs::Event::DropOut { tab, position } => self.layout.update(cx, |layout, cx| {
                layout.tab_dropped(*tab, *position, cx);
            }),
            viewtabs::Event::DragCancel => self.layout.update(cx, LayoutView::tab_drag_cancelled),
            viewtabs::Event::Menu { tab, at } => self.open_tab_menu((*tab, *at), window, cx),
            viewtabs::Event::DropChat { chat, at } => self.drop_chat_on_strip(chat, *at, cx),
            _ => {},
        }
    }

    pub(crate) fn perform_layout(
        &mut self,
        event: &LayoutEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            LayoutEvent::Apply(one) => return self.apply_from_strip(slice::from_ref(one), cx),
            LayoutEvent::StripFocus { pane } => {
                let focus = Command::FocusPane { pane: pane.clone() };
                self.state.apply_from_strip(vec![focus]);
                self.source.native().focus(pane, window, cx);
            },
            LayoutEvent::Announce(text) => {
                return self.show_notice(NoticeKey::Command, (ToastKind::Info, text.clone()), cx);
            },
            LayoutEvent::TabPath { action, path } => self.act_on_path(*action, path, cx),
            LayoutEvent::OpenChat {
                chat,
                tab,
                placement,
            } => self.drop_chat(chat, (*tab, placement), cx),
            LayoutEvent::OpenFile { path, chat, onto } => self.drop_file((path, chat, onto), cx),
            LayoutEvent::OpenHostFiles { paths, onto } => self.drop_host_files((paths, onto)),
            LayoutEvent::StageChat { chat } => {
                self.open_chat(core_panes::chat_params(chat), None, cx);
            },
            LayoutEvent::DropTab {
                tab,
                onto,
                placement,
            } => self.drop_view(*tab, (*onto, placement), cx),
            LayoutEvent::ReviewBranch { onto } => return self.review_in(onto, cx),
            LayoutEvent::ReloadTab { pane } => return self.reload_tab(pane, cx),
            LayoutEvent::RenameTab { pane, current } => {
                return self.ask_rename((pane, current), window, cx);
            },
            LayoutEvent::Hovered => return self.sync(cx),
            LayoutEvent::NewThread => {
                return self.run_shell_command(ShellCommand::NewTab, window, cx);
            },
            _ => return,
        }
        self.refresh(cx);
    }

    fn on_sidebar(
        &mut self,
        _: Entity<Sidebar>,
        event: &sidebarview::Event,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            sidebarview::Event::Held(rows) => return self.close_held(rows, cx),
            sidebarview::Event::PressedOpen => return self.state.keyboard.undo_press(),
            sidebarview::Event::KeyboardTaken => {
                self.state.keyboard.lend();
                return self.sync(cx);
            },
            sidebarview::Event::KeyboardReturned => {
                self.state.keyboard.take_back();
                return self.sync(cx);
            },
            sidebarview::Event::PreferencesChanged => {},
            _ => return,
        }
        let preferences = self.sidebar.read(cx).preferences();
        let saved = self.ports.preferences.save(&preferences);
        match save_failure(&saved) {
            None => self.clear_notice(NoticeKey::Preferences, cx),
            Some(text) => {
                tracing::warn!(%text, "saving the sidebar preferences failed");
                self.show_notice(NoticeKey::Preferences, (ToastKind::Error, text), cx);
            },
        }
        self.apply_space_theme(cx);
        self.refresh(cx);
    }

    fn close_held(
        &mut self,
        rows: &[sidebar::RowId],
        cx: &mut Context<'_, Self>,
    ) {
        let chats: Vec<String> = rows.iter().map(|row| row.as_str().to_owned()).collect();
        self.close_leaving((&chats, &[]), Closing::Panes, cx);
    }

    pub(crate) fn close_departed(
        &mut self,
        left: (&[String], &[String]),
        cx: &mut Context<'_, Self>,
    ) {
        self.close_leaving(left, Closing::Departed, cx);
        self.state.forget_closed_in(left.1);
    }

    fn close_leaving(
        &mut self,
        (chats, spaces): (&[String], &[String]),
        closing: fn(Vec<Command>) -> Closing,
        cx: &mut Context<'_, Self>,
    ) {
        let on_screen = self.layout.read(cx).shown_tab();
        let on_screen = on_screen.and_then(|tab| Some((tab, self.owner_of(tab)?)));
        let scope = self.tab_scope();
        let commands = self.state.departing((chats, spaces), scope);
        let layout = self.state.layout();
        let (saved, unsaved) = split_unsaved(layout, commands, &self.state.dirty());
        if !saved.is_empty() {
            self.apply_guarded(saved, cx);
        }
        if let Some(shown) = on_screen {
            self.keep_showing(shown, cx);
        }
        if unsaved.is_empty() {
            return;
        }
        let request = CloseRequest {
            closing: closing(unsaved),
            gone: spaces.to_vec(),
        };
        self.guard(request, cx);
    }
}

fn save_failure<E: std::fmt::Display>(saved: &Result<(), E>) -> Option<String> {
    saved
        .as_ref()
        .err()
        .map(|error| format!("Sidebar preferences could not be saved: {error}"))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::panes::kinds::pane_spec::PaneSpec;
    use crate::panes::tracking::open_chats;
    use crate::shell::dialogs::unsaved::close_choice::CloseChoice;
    use crate::shell::shell_view::test_support::shown_and_focused;
    use crate::shell::shell_view::tests::{
        Opened, open_shell, open_shell_over, open_started_shell, own_keyboard_by_page, placed,
        register_chat,
    };
    use crate::test_support::FakeDocuments;
    use gpui::{Pixels, Point, ScrollDelta, ScrollEvent, TouchPhase, point, px};
    use keymap::ContextualCommand;

    fn is_terminal(
        layout: &layout::Layout,
        pane: &protocol::PaneId,
    ) -> bool {
        let kind = layout.pane(pane).map(|instance| instance.type_id.as_str());
        kind == Some(core_panes::TERMINAL)
    }

    fn terminals(shell: &ShellView) -> Vec<protocol::PaneId> {
        let layout = shell.state.layout();
        let tab = shell
            .state
            .showing()
            .map_or_else(Vec::new, layout::Tab::pane_ids);
        tab.into_iter()
            .filter(|pane| is_terminal(layout, pane))
            .collect()
    }

    #[derive(Clone, Copy, Debug)]
    enum Leaving {
        HeldForDeletion,
        Departed,
    }

    const LEAVING_CASES: [(Leaving, CloseChoice, bool); 4] = [
        (Leaving::HeldForDeletion, CloseChoice::Cancel, true),
        (Leaving::HeldForDeletion, CloseChoice::Discard, false),
        (Leaving::Departed, CloseChoice::Cancel, true),
        (Leaving::Departed, CloseChoice::Discard, false),
    ];

    #[gpui::test]
    fn a_departed_space_leaves_no_tab_to_reopen(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let reopenable = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.open_settings();
            let space = shell.state.space();
            shell.close_departed((&["t1".to_owned()], &[space]), cx);
            opened.space.delete("t1");
            shell.state.reopenable()
        });
        assert!(!reopenable);
    }

    fn with_an_unsaved_file_and_a_second_chat(opened: &mut Opened) -> [protocol::PaneId; 3] {
        let chat = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, cx| {
            let spec = PaneSpec::editor("t1", "src/a.rs").unwrap();
            shell.state.open_spec(spec.clone());
            let file = shell.state.document_pane(&spec).unwrap();
            shell.state.mark_dirty(file.clone());
            crate::test_support::open_chat_beside(&mut shell.state, "t2");
            let second = open_chats::panes_showing(shell.state.layout(), &["t2".to_owned()]);
            shell.refresh(cx);
            [chat, file, second[0].clone()]
        })
    }

    fn still_open(
        opened: &Opened,
        panes: &[protocol::PaneId; 3],
    ) -> [bool; 3] {
        let layout = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.layout().clone());
        panes.each_ref().map(|pane| layout.pane(pane).is_some())
    }

    fn leave(
        shell: &mut ShellView,
        leaving: Leaving,
        cx: &mut Context<'_, ShellView>,
    ) {
        match leaving {
            Leaving::HeldForDeletion => shell.close_held(&["t1".into(), "t2".into()], cx),
            Leaving::Departed => {
                shell.close_departed((&["t1".to_owned(), "t2".to_owned()], &[]), cx);
            },
        }
    }

    fn answer(
        opened: &mut Opened,
        choice: CloseChoice,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.choose_closing(choice, window, cx);
        });
    }

    #[gpui::test]
    fn chats_leaving_close_their_saved_panes_at_once_and_ask_only_about_unsaved_ones(
        cx: &mut TestAppContext
    ) {
        for (leaving, choice, kept) in LEAVING_CASES {
            let mut opened = open_shell(cx);
            let panes = with_an_unsaved_file_and_a_second_chat(&mut opened);
            let shell = opened.shell.clone();
            shell.update(&mut opened.window, |shell, cx| leave(shell, leaving, cx));
            let asking = still_open(&opened, &panes);
            assert_eq!(asking, [true, true, false], "{leaving:?} {choice:?}");
            answer(&mut opened, choice);
            let answered = still_open(&opened, &panes);
            assert_eq!(answered, [kept, kept, false], "{leaving:?} {choice:?}");
        }
    }

    fn composer_in(space: &str) -> Command {
        let instance = layout::PaneInstance {
            pane_id: protocol::PaneId::new("composing").unwrap(),
            type_id: core_panes::chat_type().unwrap(),
            params: core_panes::chat_params("t4").unwrap(),
            state: protocol::PaneState::default(),
        };
        Command::Compose {
            space: layout::SpaceId::new(space),
            instance,
        }
    }

    fn with_an_unsaved_file_in_another_space(opened: &mut Opened) -> protocol::PaneId {
        opened.space.know(("t3", "p2"));
        let space = std::rc::Rc::clone(&opened.space);
        opened.shell.update(&mut opened.window, |shell, cx| {
            space.select("p2");
            crate::test_support::open_chat(&mut shell.state, "t3");
            let spec = PaneSpec::editor("t3", "src/b.rs").unwrap();
            shell.state.open_spec(spec.clone());
            let file = shell.state.document_pane(&spec).unwrap();
            shell.state.mark_dirty(file.clone());
            shell.state.apply(vec![composer_in("p2")]);
            space.select("p1");
            shell.refresh(cx);
            file
        })
    }

    fn alerts_asked(opened: &Opened) -> usize {
        let asked = |call: &&webview::Call| matches!(call, webview::Call::AskAlert { .. });
        opened.mock.calls().iter().filter(asked).count()
    }

    const PROJECT_CASES: [(usize, bool); 2] = [(0, true), (1, false)];

    type Seen = (usize, Option<String>, bool);

    fn seen_by(
        shell: &ShellView,
        file: &protocol::PaneId,
    ) -> Seen {
        let layout = shell.state.layout();
        let tab = layout.tab_of(file);
        let shown = shell.state.showing().map(layout::Tab::id);
        let space = tab.map(|tab| tab.space().to_owned());
        let in_view = shown == tab.map(layout::Tab::id);
        (layout.composers().count(), space, in_view)
    }

    fn asking_about(
        opened: &Opened,
        file: &protocol::PaneId,
    ) -> Seen {
        let shell = &opened.shell;
        shell.read_with(&opened.window, |shell, _| seen_by(shell, file))
    }

    fn delete_the_other_project(opened: &mut Opened) {
        let (chats, spaces) = (["t3".to_owned()], ["p2".to_owned()]);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.close_departed((&chats, &spaces), cx);
        });
    }

    #[gpui::test]
    fn a_project_leaving_with_its_chat_asks_once_and_keeps_what_it_asks_about_in_view(
        cx: &mut TestAppContext
    ) {
        for (button, kept) in PROJECT_CASES {
            let mut opened = open_started_shell(cx);
            let file = with_an_unsaved_file_in_another_space(&mut opened);
            let before = alerts_asked(&opened);
            opened.mock.press_button(button);
            delete_the_other_project(&mut opened);
            let asking = asking_about(&opened, &file);
            assert_eq!(asking, (0, Some("p1".to_owned()), true), "button {button}");
            opened.window.run_until_parked();
            assert_eq!(alerts_asked(&opened) - before, 1, "one question");
            let open = asking_about(&opened, &file).1.is_some();
            assert_eq!(open, kept, "button {button}");
        }
    }

    #[derive(Clone, Copy)]
    enum Summon {
        Pull,
        SpaceButton,
        HostButton,
        SearchKey,
    }

    const SUMMONS: [(&str, Summon); 4] = [
        ("pull", Summon::Pull),
        ("space button", Summon::SpaceButton),
        ("host button", Summon::HostButton),
        ("search key", Summon::SearchKey),
    ];

    fn with_a_page_typing(cx: &mut TestAppContext) -> Opened {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&["p1"]);
            shell.data.sync_projects();
            shell.on_data_changed(cx);
        });
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        own_keyboard_by_page(&mut opened);
        opened
    }

    fn page_holds_keys(opened: &mut Opened) -> bool {
        let pane = opened.pane.clone();
        shown_and_focused(opened, &pane).1
    }

    fn centre(
        opened: &mut Opened,
        control: &'static str,
    ) -> Point<Pixels> {
        let bounds = opened.window.debug_bounds(control).expect(control);
        bounds.center()
    }

    fn scroll(
        opened: &mut Opened,
        at: Point<Pixels>,
        (touch_phase, down): (TouchPhase, f32),
    ) {
        opened.window.simulate_event(ScrollEvent {
            position: at,
            delta: ScrollDelta::Pixels(point(px(0.0), px(down))),
            touch_phase,
            ..ScrollEvent::default()
        });
        opened.window.run_until_parked();
    }

    fn summon(
        opened: &mut Opened,
        how: Summon,
    ) {
        match how {
            Summon::Pull => {
                let at = centre(opened, "sidebar-header") + point(px(0.0), px(200.0));
                scroll(opened, at, (TouchPhase::Started, 0.0));
                scroll(opened, at, (TouchPhase::Moved, 125.0));
                scroll(opened, at, (TouchPhase::Ended, 0.0));
            },
            Summon::SpaceButton => click_on(opened, "space-button"),
            Summon::HostButton => click_on(opened, "sidebar-hosts"),
            Summon::SearchKey => press_search_key(opened),
        }
    }

    fn press_search_key(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_contextual(ContextualCommand::Search, window, cx);
        });
        opened.window.run_until_parked();
    }

    fn click_on(
        opened: &mut Opened,
        control: &'static str,
    ) {
        let at = centre(opened, control);
        opened.window.simulate_click(at, gpui::Modifiers::none());
        opened.window.run_until_parked();
    }

    fn typed_into_search(opened: &mut Opened) -> bool {
        opened.window.simulate_input("t");
        opened.window.run_until_parked();
        opened.window.debug_bounds("space-search-clear").is_some()
    }

    #[gpui::test]
    fn every_opening_takes_the_keyboard_from_a_page_and_gives_it_back(cx: &mut TestAppContext) {
        for (name, how) in SUMMONS {
            let mut opened = with_a_page_typing(cx);
            assert!(page_holds_keys(&mut opened), "{name}: typing in the page");
            summon(&mut opened, how);
            assert!(!page_holds_keys(&mut opened), "{name}: handed off");
            assert!(typed_into_search(&mut opened), "{name}: typed");
            opened.window.simulate_keystrokes("escape escape");
            opened.window.run_until_parked();
            assert!(page_holds_keys(&mut opened), "{name}: given back");
        }
    }

    fn open_under_it(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.give_keyboard_to_pane();
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
    }

    fn start_creating_a_space(opened: &mut Opened) {
        summon(opened, Summon::SpaceButton);
        click_on(opened, "overview-new");
    }

    fn press_into_the_page(opened: &mut Opened) {
        let pane = opened.pane.clone();
        let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        let pressed = panehost::IpcMessage { pane, text };
        let shell = opened.shell.clone();
        opened.window.update(|window, cx| {
            shell.update(cx, |shell, cx| shell.on_ipc(pressed, window, cx));
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn the_create_space_form_keeps_the_keyboard_from_the_page_until_it_closes(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_a_page_typing(cx);
        start_creating_a_space(&mut opened);
        assert!(!page_holds_keys(&mut opened), "the form types");
        open_under_it(&mut opened);
        assert!(
            !page_holds_keys(&mut opened),
            "an open under it takes nothing"
        );
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(page_holds_keys(&mut opened), "given back");
    }

    #[gpui::test]
    fn a_page_pressed_beside_an_open_form_takes_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = with_a_page_typing(cx);
        start_creating_a_space(&mut opened);
        let before = opened.mock.calls().len();
        press_into_the_page(&mut opened);
        assert!(page_holds_keys(&mut opened));
        let handed = opened.mock.calls()[before..]
            .iter()
            .any(|call| matches!(call, webview::Call::FocusParent { .. }));
        assert!(!handed, "the pressed page is never taken from");
    }

    type OpensNative = fn(&mut Opened);

    fn a_code_editor(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.open_spec(PaneSpec::editor("t1", "src/a.ts"), cx);
        });
    }

    fn a_terminal(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
        });
    }

    fn chat_typing_beside(
        cx: &mut TestAppContext,
        open_native: OpensNative,
    ) -> (Opened, protocol::PaneId) {
        let documents = std::rc::Rc::new(FakeDocuments::default());
        documents.holding("src/a.ts", "a");
        documents.loading("t1");
        let mut opened = placed(open_shell_over(cx, &documents));
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&["p1"]);
            shell.data.list_repo_chat(("p1", "t1"), "repo");
            shell.refresh(cx);
        });
        register_chat(&mut opened);
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        open_native(&mut opened);
        opened.window.run_until_parked();
        let native = opened.shell.read_with(&opened.window, |shell, _| {
            let tab = shell.state.showing().expect("a tab");
            tab.focused().cloned().expect("the new pane")
        });
        press_into_the_page(&mut opened);
        own_keyboard_by_page(&mut opened);
        (opened, native)
    }

    fn press_pane(
        opened: &mut Opened,
        pane: &protocol::PaneId,
    ) {
        let selector = format!("pane-part-{pane}").leak();
        click_on(opened, selector);
    }

    fn rests_on_shell(opened: &mut Opened) -> bool {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, _| {
            shell.focus.is_focused(window)
        })
    }

    #[gpui::test]
    fn a_native_editor_or_terminal_pressed_beside_a_typing_page_keeps_the_keyboard(
        cx: &mut TestAppContext
    ) {
        let cases: [(&str, OpensNative); 2] = [("editor", a_code_editor), ("terminal", a_terminal)];
        for (name, open_native) in cases {
            let (mut opened, native) = chat_typing_beside(cx, open_native);
            assert!(page_holds_keys(&mut opened), "{name}: typing in the chat");
            press_pane(&mut opened, &native);
            assert!(!page_holds_keys(&mut opened), "{name}: pressed");
            assert!(!rests_on_shell(&mut opened), "{name}: it has GPUI focus");
            open_under_it(&mut opened);
            assert!(!page_holds_keys(&mut opened), "{name}: kept");
        }
    }

    #[gpui::test]
    fn typing_after_pressing_the_code_editor_lands_in_it(cx: &mut TestAppContext) {
        let (mut opened, editor) = chat_typing_beside(cx, a_code_editor);
        press_pane(&mut opened, &editor);
        opened.window.simulate_input("x");
        opened.window.run_until_parked();
        let dirty = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.dirty());
        assert!(dirty.contains(&editor), "{dirty:?}");
    }

    fn press_address_bar(
        opened: &mut Opened,
        browser: &protocol::PaneId,
    ) {
        let selector: &'static str = format!("pane-part-{browser}").leak();
        let part = opened.window.debug_bounds(selector).expect(selector);
        let at = point(part.center().x, part.top() + px(20.0));
        opened.window.simulate_click(at, gpui::Modifiers::none());
        opened.window.run_until_parked();
    }

    fn a_browser(opened: &mut Opened) {
        opened
            .shell
            .update(&mut opened.window, ShellView::new_browser);
    }

    #[gpui::test]
    fn leaving_the_address_bar_hands_the_keyboard_to_its_page(cx: &mut TestAppContext) {
        let (mut opened, browser) = chat_typing_beside(cx, a_browser);
        press_address_bar(&mut opened, &browser);
        opened.window.simulate_input("example.org");
        opened.window.simulate_keystrokes("enter");
        opened.window.run_until_parked();
        assert!(shown_and_focused(&mut opened, &browser).1, "enter");
        press_address_bar(&mut opened, &browser);
        assert!(!shown_and_focused(&mut opened, &browser).1, "the bar");
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(shown_and_focused(&mut opened, &browser).1, "escape");
    }

    #[gpui::test]
    fn closing_leaves_a_keyboard_the_shell_already_had_in_the_shell(cx: &mut TestAppContext) {
        let mut opened = with_a_page_typing(cx);
        click_on(&mut opened, "sidebar-footer");
        assert!(!page_holds_keys(&mut opened), "a press took it");
        summon(&mut opened, Summon::Pull);
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(!page_holds_keys(&mut opened));
    }

    #[gpui::test]
    fn the_search_key_takes_the_keyboard_back_from_a_page_pressed_while_open(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_a_page_typing(cx);
        summon(&mut opened, Summon::Pull);
        let pane = opened.pane.clone();
        let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        let pressed = panehost::IpcMessage { pane, text };
        let shell = opened.shell.clone();
        opened.window.update(|window, cx| {
            shell.update(cx, |shell, cx| shell.on_ipc(pressed, window, cx));
        });
        own_keyboard_by_page(&mut opened);
        assert!(page_holds_keys(&mut opened), "pressed into the page");
        summon(&mut opened, Summon::SearchKey);
        assert!(!page_holds_keys(&mut opened), "taken again");
        assert!(typed_into_search(&mut opened));
        opened.window.simulate_keystrokes("escape escape");
        opened.window.run_until_parked();
        assert!(page_holds_keys(&mut opened), "given back");
    }

    #[gpui::test]
    fn a_pull_takes_the_keyboard_from_a_terminal_and_gives_it_back(cx: &mut TestAppContext) {
        let mut opened = with_a_page_typing(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
        });
        opened.window.run_until_parked();
        let first = shell.update(&mut opened.window, |shell, _| terminals(shell))[0].clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_layout(&LayoutEvent::StripFocus { pane: first }, window, cx);
        });
        opened.window.run_until_parked();
        let terminal = opened.window.update(|window, cx| window.focused(cx));
        summon(&mut opened, Summon::Pull);
        assert!(typed_into_search(&mut opened));
        opened.window.simulate_keystrokes("escape escape");
        opened.window.run_until_parked();
        let back = opened.window.update(|window, cx| window.focused(cx));
        assert_eq!(back, terminal);
    }

    #[gpui::test]
    fn pressing_a_terminal_s_tab_hands_that_terminal_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
            shell.new_terminal(window, cx);
            window.focus(&shell.focus, cx);
        });
        let first = shell.update(&mut opened.window, |shell, _| terminals(shell))[0].clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_layout(&LayoutEvent::StripFocus { pane: first }, window, cx);
        });
        opened.window.run_until_parked();
        let on_shell = shell.update_in(&mut opened.window, |shell, window, _| {
            shell.focus.is_focused(window)
        });
        assert!(!on_shell, "the terminal took the keyboard from the strip");
    }

    #[test]
    fn a_failed_save_says_why_and_a_good_one_says_nothing() {
        let cases = [
            (Ok(()), None),
            (
                Err("disk full"),
                Some("Sidebar preferences could not be saved: disk full".to_owned()),
            ),
        ];
        for (saved, expected) in cases {
            assert_eq!(save_failure(&saved), expected);
        }
    }

    #[derive(Debug, Clone, Copy, PartialEq)]
    enum Handed {
        Saved,
        Unsaved,
        UnsavedElsewhere,
    }

    fn unsaved_file_of_t1(shell: &mut ShellView) -> protocol::PaneId {
        let spec = PaneSpec::editor("t1", "src/a.rs").unwrap();
        shell.state.open_spec(spec.clone());
        let file = shell.state.document_pane(&spec).unwrap();
        shell.state.mark_dirty(file.clone());
        file
    }

    type Left = (Option<String>, Option<String>, bool, bool);

    fn remove_the_owner_of_a_shared_tab(
        cx: &mut TestAppContext,
        handed: Handed,
    ) -> Left {
        let mut opened = crate::shell::shell_view::test_support::listed(cx);
        for (chat, space) in [("t1", "p1"), ("t2", "p2"), ("t3", "p2")] {
            opened.space.know((chat, space));
        }
        let space = std::rc::Rc::clone(&opened.space);
        opened.shell.update(&mut opened.window, |shell, cx| {
            space.select("p2");
            crate::test_support::open_chat(&mut shell.state, "t3");
            space.select("p1");
            let shared = shell.state.layout().tabs()[0].id();
            crate::test_support::open_chat_beside(&mut shell.state, "t2");
            let layout = shell.state.layout();
            let survivor = open_chats::panes_showing(layout, &["t2".to_owned()]).remove(0);
            let file = (handed != Handed::Saved).then(|| unsaved_file_of_t1(shell));
            let on_screen = match handed {
                Handed::UnsavedElsewhere => "p2",
                Handed::Saved | Handed::Unsaved => "p1",
            };
            space.select(on_screen);
            shell.refresh(cx);
            space.select("p2");
            shell.close_departed((&["t1".to_owned()], &["p1".to_owned()]), cx);
            let layout = shell.state.layout();
            let shown = shell.state.showing().map(layout::Tab::id);
            let owner = layout.tab_of(&survivor).map(|tab| tab.space().to_owned());
            let in_view = |pane| layout.tab_of(pane).map(layout::Tab::id) == shown;
            let asked_in_view = file.as_ref().is_none_or(in_view);
            let chosen = shell.data.active_project();
            (owner, chosen, shown == Some(shared), asked_in_view)
        })
    }

    #[gpui::test]
    fn removing_the_space_that_owns_the_tab_on_screen_follows_the_survivor(
        cx: &mut TestAppContext
    ) {
        for handed in [Handed::Saved, Handed::Unsaved] {
            let left = remove_the_owner_of_a_shared_tab(&mut *cx, handed);
            let heir = Some("p2".to_owned());
            assert_eq!(left, (heir.clone(), heir, true, true), "{handed:?}");
        }
    }

    #[gpui::test]
    fn a_handed_over_tab_off_screen_never_hides_what_is_asked_about(cx: &mut TestAppContext) {
        let (_, _, shared, asked_in_view) =
            remove_the_owner_of_a_shared_tab(cx, Handed::UnsavedElsewhere);
        assert_eq!((shared, asked_in_view), (false, true));
    }
}
