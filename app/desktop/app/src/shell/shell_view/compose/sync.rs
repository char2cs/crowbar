use gpui::Context;
use layoutview::ChromeContext;
use panehost::{Overlays, PaneWindow, focused_chat};
use ui::{Theme, ToastKind};
use viewtabs::SidebarState;

use crate::panes::strip::tracking::focus::active_file;
use crate::panes::surface::content::source::holes::overlays;
use crate::shell::shell_view::ShellView;
use crate::shell::window::frame::chrome;
use crate::shell::window::notice::notice_key::NoticeKey;

impl ShellView {
    fn chrome(
        &self,
        cx: &Context<'_, Self>,
    ) -> (ChromeContext, SidebarState) {
        chrome::of(&self.sidebar.read(cx).preferences())
    }

    pub(crate) fn refresh(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.drop_stale_new_thread(cx);
        self.follow_footer(cx);
        self.follow_pane_modal_title(cx);
        self.follow_focused_space(cx);
        let layout = self.state.layout();
        let space = self.state.space();
        let focused = self.state.showing().and_then(layout::Tab::focused);
        self.source.native().follow((layout, focused), &self.keymap);
        let tab = layout.showing(&space).cloned();
        self.data.follow(
            store::Follower::MAIN,
            focused_chat(layout, &space).as_deref(),
        );
        self.data.watch_chats(panehost::tab_chats(layout));
        let active = active_file::active_file(layout, &space);
        self.sidebar.update(cx, |sidebar, cx| {
            sidebar.set_active_file(active, cx);
        });
        let departed = self.follow_floating(cx);
        self.push_tabs(cx);
        let (chrome, sidebar_state) = self.chrome(cx);
        self.tabs
            .update(cx, |bar, cx| bar.set_sidebar(sidebar_state, cx));
        self.layout.update(cx, |view, cx| {
            view.set_chrome(chrome, cx);
            view.set_tab(tab, cx);
        });
        self.announce_evictions(cx);
        self.drop_toasts_of_closed_panes(cx);
        self.sync(cx);
        self.settle_floating(departed, cx);
        self.check_swipe(cx);
        self.state.publish_tabs();
        cx.notify();
    }

    pub(crate) fn sync(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((parent, area)) = self.pane_area.placement else {
            return;
        };
        let visible = self.shown_panes(area, cx);
        self.state
            .set_theme(Theme::in_window(self.pane_area.window.window_id(), cx));
        let handle = self.layout.read(cx).handle_hole(cx);
        let overlays = Overlays {
            spared: self.spared_pane(cx),
            ..overlays(self.pane_area.cover.read(cx), handle, area)
        };
        let main = PaneWindow::new(parent, visible).with_overlays(overlays);
        let floating = self.floating_windows(cx);
        let outcome = self.state.sync((main, floating), self.source.as_ref());
        self.show_frozen(cx);
        self.apply_outcome(outcome, cx);
    }

    fn announce_evictions(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(text) = ideshell::closed_for_room(&self.state.take_evicted()) {
            self.show_notice(NoticeKey::Command, (ToastKind::Info, text), cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{MouseButton, TestAppContext};

    use crate::shell::shell_view::test_support::{
        Opened, open_started_shell, own_keyboard_by_page, page_focuses, register_chat,
    };

    fn click(
        opened: &mut Opened,
        at: gpui::Point<gpui::Pixels>,
    ) {
        opened.window.simulate_click(at, gpui::Modifiers::none());
        opened.window.run_until_parked();
    }

    fn click_control(
        opened: &mut Opened,
        control: &'static str,
    ) {
        let bounds = opened.window.debug_bounds(control).expect(control);
        click(opened, bounds.center());
    }

    fn popover_open(opened: &mut Opened) -> bool {
        !ui::testing::covered(&mut opened.window).1.is_empty()
    }

    fn open_popover(cx: &mut TestAppContext) -> Opened {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&["p1"]);
            shell.data.list_chat(("p1", "t1"), "t1");
            shell.data.sync_projects();
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        click_control(&mut opened, "space-button");
        click_control(&mut opened, "overview-new");
        let icon = opened
            .window
            .debug_bounds("space-draft-icon")
            .expect("the new space's icon");
        opened
            .window
            .simulate_click(icon.center(), gpui::Modifiers::none());
        assert!(popover_open(&mut opened), "open");
        opened
    }

    fn cuts(mock: &webview::MockPlatform) -> Vec<Option<webview::Bounds>> {
        let cut = |call: &webview::Call| match call {
            webview::Call::SetCutout { hole, .. } => Some(*hole),
            _ => None,
        };
        mock.calls().iter().filter_map(cut).collect()
    }

    #[gpui::test]
    fn hovering_a_split_pane_cuts_its_handle_out_of_the_web_view_under_it(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let pane = opened.pane.clone();
        let layout = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.layout.clone());
        let tab = layout
            .read_with(&opened.window, |view, _| view.shown_tab())
            .expect("a tab");
        let placement = layout::Placement {
            target: pane.clone(),
            edge: layout::Edge::Right,
        };
        let chat = "t2".into();
        let open = layoutview::LayoutEvent::OpenChat {
            chat,
            tab,
            placement,
        };
        layout.update(&mut opened.window, |_, cx| cx.emit(open));
        opened.window.run_until_parked();
        let before = cuts(&opened.mock).len();
        layout.update(&mut opened.window, |view, cx| view.page_entered(&pane, cx));
        opened.window.run_until_parked();
        let hole = cuts(&opened.mock).get(before).copied().flatten();
        assert!(
            hole.is_some(),
            "the handle's hole is cut from the page under it"
        );
        layout.update(&mut opened.window, |view, cx| view.page_left(&pane, cx));
        opened.window.run_until_parked();
        assert_eq!(cuts(&opened.mock).last(), Some(&None), "whole again");
    }

    #[gpui::test]
    fn a_press_on_a_page_closes_a_popover_and_the_page_takes_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = open_popover(cx);
        own_keyboard_by_page(&mut opened);
        let before = page_focuses(&opened.mock);
        let pane = opened.pane.clone();
        let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
        let pressed = panehost::IpcMessage { pane, text };
        let shell = opened.shell.clone();
        opened.window.update(|window, cx| {
            shell.update(cx, |shell, cx| shell.on_ipc(pressed, window, cx));
        });
        opened.window.run_until_parked();
        assert!(!popover_open(&mut opened), "closed");
        assert!(
            page_focuses(&opened.mock) > before,
            "the page has the keyboard"
        );
    }

    #[gpui::test]
    fn a_prompt_closed_with_escape_gives_the_keyboard_back_to_the_page(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        let pane = opened.pane.clone();
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.ask_rename((&pane, "Chat"), window, cx);
            });
        opened.window.run_until_parked();
        own_keyboard_by_page(&mut opened);
        let before = page_focuses(&opened.mock);
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(
            page_focuses(&opened.mock) > before,
            "the page that owns the keyboard has it again"
        );
    }

    #[gpui::test]
    fn dragging_a_tab_along_the_strip_never_touches_the_web_views(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let window = &mut opened.window;
        let slot = window.debug_bounds("tab-slot-0").expect("slot").center();
        let (none, left) = (gpui::Modifiers::none(), MouseButton::Left);
        let off = |x: f32, y: f32| slot + gpui::point(gpui::px(x), gpui::px(y));
        window.simulate_mouse_down(slot, left, none);
        window.run_until_parked();
        let before = opened.mock.calls().len();
        for (x, y) in [(10.0, 0.0), (30.0, 4.0), (60.0, 12.0), (90.0, -8.0)] {
            window.simulate_mouse_move(off(x, y), left, none);
            window.run_until_parked();
        }
        assert!(window.debug_bounds("tab-ghost").is_some(), "held");
        let during = opened.mock.calls().split_off(before);
        assert!(during.is_empty(), "{during:?}");
    }

    #[gpui::test]
    fn carrying_a_tab_about_leaves_the_web_views_alone(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let window = &mut opened.window;
        let slot = window.debug_bounds("tab-slot-0").expect("slot").center();
        let (none, left) = (gpui::Modifiers::none(), MouseButton::Left);
        let to = |x: f32| gpui::point(gpui::px(x), gpui::px(300.0));
        window.simulate_mouse_down(slot, left, none);
        window.simulate_mouse_move(slot + gpui::point(gpui::px(8.0), gpui::px(0.0)), left, none);
        window.simulate_mouse_move(to(500.0), left, none);
        let covered = opened.mock.calls().len();
        for x in [520.0, 540.0, 560.0] {
            window.simulate_mouse_move(to(x), left, none);
        }
        let during = opened.mock.calls().split_off(covered);
        assert!(during.is_empty(), "{during:?}");
    }
}
