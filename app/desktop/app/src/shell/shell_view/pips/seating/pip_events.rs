use gpui::{Context, Window};
use layout::TabId;

use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn on_pip_sidebar(
        &mut self,
        event: &sidebarview::Event,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            sidebarview::Event::Held(rows) => self.close_held(rows, cx),
            sidebarview::Event::PanelPlaced => self.sync(cx),
            sidebarview::Event::PressedOpen => self.state.keyboard.undo_press(),
            sidebarview::Event::KeyboardTaken => {
                self.state.keyboard.lend();
                self.sync(cx);
            },
            sidebarview::Event::KeyboardReturned => {
                self.state.keyboard.take_back();
                self.sync(cx);
            },
            _ => {},
        }
    }

    pub(crate) fn pip_sidebar_changed(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Seat::Pinned(tab) = self.seat_of_window(window) {
            self.dress_pip(tab, cx);
        }
        self.forward_bindings(window, cx);
    }

    pub(crate) fn pip_resized(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.forward_bindings(window, cx);
    }

    pub(crate) fn on_pip_gpui_activation(
        &mut self,
        tab: TabId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !ui::WindowActivity::is_reported(window, cx) {
            self.pip_activated(tab, window, cx);
        }
    }

    pub(crate) fn on_pip_reported_activation(
        &mut self,
        tab: TabId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if ui::WindowActivity::has_just_changed(window, cx) {
            self.pip_activated(tab, window, cx);
        }
    }

    fn pip_activated(
        &mut self,
        tab: TabId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !ui::WindowActivity::of(window, cx) {
            self.cancel_swipe(cx);
            let sidebar = self.sidebar_of(Seat::Pinned(tab)).clone();
            return sidebar.update(cx, |sidebar, cx| sidebar.cancel_drag(window, cx));
        }
        self.state.take_seat(Seat::Pinned(tab));
        self.refresh(cx);
        self.state.apply_keyboard();
    }

    pub(crate) fn pip_covered(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.check_swipe(cx);
        self.sync(cx);
    }

    pub(crate) fn take_main_seat(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !ui::WindowActivity::of(window, cx) || self.state.seat() == Seat::Main {
            return;
        }
        self.state.take_seat(Seat::Main);
        self.refresh(cx);
    }

    pub(crate) fn show_main_window_beside(
        &mut self,
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) {
        let space = self
            .state
            .layout()
            .tab(tab)
            .map(|tab| tab.space().to_owned());
        let shown = self.data.active_project();
        let elsewhere = space.filter(|space| !space.is_empty() && shown.as_ref() != Some(space));
        if let Some(space) = elsewhere {
            self.choose_space(&space);
            self.sidebar.update(cx, sidebarview::Sidebar::data_changed);
        }
        let main = self.window_of_seat(Seat::Main);
        cx.defer(move |cx| raise(main, cx));
    }

    pub(crate) fn reveal_floating(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        for seat in self.state.take_revealed() {
            let window = self.window_of_seat(seat);
            cx.defer(move |cx| raise(window, cx));
        }
    }
}

fn raise(
    window: gpui::AnyWindowHandle,
    cx: &mut gpui::App,
) {
    let raised = window.update(cx, |_, window, _| window.activate_window());
    raised.unwrap_or_default();
}

#[cfg(test)]
mod tests {
    use gpui::{Entity, TestAppContext, VisualTestContext};
    use layout::{Command, TabId};

    use crate::shell::shell_state::seat::Seat;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::pips::test_support::{
        FLOATING, act_in, float, tab_of, tabs, with_two_tabs,
    };
    use crate::shell::shell_view::test_support::Opened;

    fn activate(
        shell: &Entity<ShellView>,
        from: &mut VisualTestContext,
        tab: TabId,
    ) {
        act_in(shell, from, |shell, _, cx| {
            shell.state.apply(vec![Command::ActivateTab { tab }]);
            shell.refresh(cx);
        });
        from.run_until_parked();
    }

    fn active(window: &mut VisualTestContext) -> bool {
        window.update(|window, _| window.is_window_active())
    }

    #[gpui::test]
    fn activating_a_tab_raises_its_window_even_from_inside_that_window(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let [floated, docked] = [tabs(&opened)[0], tabs(&opened)[1]];
        let mut pip = float(&mut opened, floated);
        let shell = opened.shell.clone();
        opened.window.update(|window, _| window.activate_window());
        opened.window.run_until_parked();
        assert!(!active(&mut pip), "behind");
        activate(&shell, &mut opened.window, floated);
        assert!(active(&mut pip), "raised from the main window");
        activate(&shell, &mut opened.window, docked);
        assert!(
            active(&mut opened.window),
            "the main window raised from itself"
        );
    }

    type Ticking = std::rc::Rc<std::cell::Cell<std::time::Instant>>;

    fn later(
        clock: &Ticking,
        pip: &mut VisualTestContext,
    ) {
        clock.set(clock.get() + std::time::Duration::from_secs(1));
        pip.update(|window, _| window.refresh());
        pip.run_until_parked();
    }

    fn lift_the_pane(
        clock: &Ticking,
        pip: &mut VisualTestContext,
    ) -> bool {
        let (none, left) = (gpui::Modifiers::none(), gpui::MouseButton::Left);
        let stage = pip.debug_bounds("workspace-stage").expect("a stage");
        let top = stage.origin + gpui::point(stage.size.width / 4.0, gpui::px(2.0));
        pip.simulate_mouse_move(top, None, none);
        later(clock, pip);
        let handle = pip.debug_bounds("pane-handle").expect("a handle");
        pip.simulate_mouse_move(handle.center(), None, none);
        later(clock, pip);
        let handle = pip.debug_bounds("pane-handle").expect("a handle");
        let grip = handle.origin + gpui::point(gpui::px(13.5), gpui::px(11.0));
        pip.simulate_mouse_down(grip, left, none);
        pip.simulate_mouse_move(
            grip + gpui::point(gpui::px(40.0), gpui::px(60.0)),
            left,
            none,
        );
        pip.run_until_parked();
        pip.update(|_, cx| cx.has_active_drag())
    }

    fn seat_of(opened: &Opened) -> Seat {
        opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.seat())
    }

    fn reported_active(window: &mut VisualTestContext) {
        window.update(|window, cx| {
            ui::WindowActivity::gained(window.window_handle().window_id(), cx);
        });
        window.run_until_parked();
    }

    #[gpui::test]
    fn a_floating_window_the_platform_reports_active_takes_the_seat_though_gpui_never_activated_it(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        opened.window.update(|window, _| window.activate_window());
        opened.window.run_until_parked();
        assert_eq!(seat_of(&opened), Seat::Main, "the main window had it");
        reported_active(&mut pip);
        assert_eq!(seat_of(&opened), Seat::Pinned(tab), "the platform said so");
    }

    #[gpui::test]
    fn the_main_window_s_focus_loss_reported_after_the_floating_window_s_gain_leaves_the_seat_with_the_floating_window(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        reported_active(&mut opened.window);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        reported_active(&mut pip);
        opened.window.update(|window, cx| {
            ui::WindowActivity::lost(window.window_handle().window_id(), cx);
        });
        opened.window.run_until_parked();
        assert_eq!(seat_of(&opened), Seat::Pinned(tab), "the floating window");
    }

    #[gpui::test]
    fn gpui_s_deactivation_of_a_floating_window_the_platform_reports_active_drops_nothing(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let clock: Ticking = std::rc::Rc::new(std::cell::Cell::new(std::time::Instant::now()));
        let ticks = std::rc::Rc::clone(&clock);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.ports.layout_clock = std::rc::Rc::new(move || ticks.get());
            crate::system::test_support::open_chat_beside(&mut shell.state, "t3");
            shell.refresh(cx);
        });
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        reported_active(&mut pip);
        assert!(lift_the_pane(&clock, &mut pip), "lifted");
        pip.deactivate_window();
        pip.run_until_parked();
        assert!(
            pip.update(|_, cx| cx.has_active_drag()),
            "the keyboard is still in the window, only a page took GPUI's focus"
        );
    }

    fn last_focused_view(opened: &Opened) -> Option<webview::Id> {
        let focused = |call: &webview::Call| match call {
            webview::Call::Focus { id } => Some(*id),
            _ => None,
        };
        opened.mock.calls().iter().rev().find_map(focused)
    }

    fn view_in_floating_window(opened: &Opened) -> Option<webview::Id> {
        let placed = |call: &webview::Call| match call {
            webview::Call::Create { id, parent, .. } | webview::Call::Reparent { id, parent }
                if *parent == FLOATING =>
            {
                Some(*id)
            },
            _ => None,
        };
        opened.mock.calls().iter().rev().find_map(placed)
    }

    #[gpui::test]
    fn a_press_on_a_page_in_the_floating_window_gives_it_the_seat_and_the_keyboard(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        reported_active(&mut opened.window);
        let pane = tab_of(&opened, tab)
            .and_then(|tab| tab.focused().cloned())
            .expect("a pane in the floating tab");
        let press = panehost::IpcMessage {
            pane,
            text: r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned(),
        };
        act_in(&opened.shell, &mut pip, |shell, window, cx| {
            shell.on_ipc(press, window, cx);
        });
        pip.run_until_parked();
        assert_eq!(seat_of(&opened), Seat::Pinned(tab), "the pressed window");
        assert_eq!(
            last_focused_view(&opened),
            view_in_floating_window(&opened),
            "the keyboard went to the page that was pressed"
        );
    }

    #[gpui::test]
    fn a_floating_window_losing_focus_drops_what_it_was_dragging(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let clock: Ticking = std::rc::Rc::new(std::cell::Cell::new(std::time::Instant::now()));
        let ticks = std::rc::Rc::clone(&clock);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.ports.layout_clock = std::rc::Rc::new(move || ticks.get());
            crate::system::test_support::open_chat_beside(&mut shell.state, "t3");
            shell.refresh(cx);
        });
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        assert!(lift_the_pane(&clock, &mut pip), "lifted");
        pip.deactivate_window();
        pip.run_until_parked();
        assert!(!pip.update(|_, cx| cx.has_active_drag()), "dropped");
    }
}
