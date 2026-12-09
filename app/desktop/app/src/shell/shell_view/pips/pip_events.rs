use gpui::{Context, Window};
use layout::TabId;

use crate::shell::shell_state::host::seat::Seat;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn on_pip_sidebar(
        &mut self,
        event: &sidebarview::Event,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            sidebarview::Event::Held(rows) => self.close_held(rows, cx),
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

    pub(crate) fn pip_activated(
        &mut self,
        tab: TabId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !window.is_window_active() {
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

    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::pips::test_support::{act_in, float, tabs, with_two_tabs};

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

    #[gpui::test]
    fn a_floating_window_losing_focus_drops_what_it_was_dragging(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let clock: Ticking = std::rc::Rc::new(std::cell::Cell::new(std::time::Instant::now()));
        let ticks = std::rc::Rc::clone(&clock);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.ports.layout_clock = std::rc::Rc::new(move || ticks.get());
            crate::test_support::open_chat_beside(&mut shell.state, "t3");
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
