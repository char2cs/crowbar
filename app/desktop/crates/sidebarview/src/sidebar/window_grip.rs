mod window_pull;

pub(crate) use window_pull::WindowPull;

use std::rc::Rc;

use gpui::{App, DispatchPhase, MouseButton, MouseDownEvent, MouseMoveEvent, Window};
use sidebar::Scope;

pub(crate) type Pull = Rc<dyn Fn(WindowPull, &mut Window)>;

pub(crate) struct WindowGrip {
    pub(crate) pull: Pull,
    held: bool,
}

impl Default for WindowGrip {
    fn default() -> Self {
        Self {
            pull: Rc::new(pull_system_window),
            held: false,
        }
    }
}

impl WindowGrip {
    pub(crate) fn press(
        &mut self,
        event: &MouseDownEvent,
        (window, scope): (&mut Window, Scope),
    ) {
        if window.default_prevented() {
            return;
        }
        self.held = event.click_count < 2 || !scope.is_window_wide();
        if !self.held {
            (self.pull)(WindowPull::Zoom, window);
        }
    }

    pub(crate) fn forget_on_the_way_down(
        &mut self,
        phase: DispatchPhase,
    ) {
        self.held &= phase != DispatchPhase::Capture;
    }

    pub(crate) fn travel(
        &mut self,
        event: &MouseMoveEvent,
        window: &mut Window,
    ) {
        let held = std::mem::take(&mut self.held);
        if held && event.pressed_button == Some(MouseButton::Left) {
            (self.pull)(WindowPull::Move, window);
        }
    }
}

pub(crate) fn claim_press(
    _: &MouseDownEvent,
    window: &mut Window,
    _: &mut App,
) {
    window.prevent_default();
}

fn pull_system_window(
    pull: WindowPull,
    window: &mut Window,
) {
    match pull {
        WindowPull::Move => window.start_window_move(),
        WindowPull::Zoom => window.zoom_window(),
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use gpui::{Modifiers, PlatformInput, TestAppContext};

    use super::*;

    fn down(click_count: usize) -> MouseDownEvent {
        MouseDownEvent {
            click_count,
            ..MouseDownEvent::default()
        }
    }

    fn moved(pressed_button: Option<MouseButton>) -> MouseMoveEvent {
        MouseMoveEvent {
            position: gpui::Point::default(),
            pressed_button,
            modifiers: Modifiers::none(),
        }
    }

    #[gpui::test]
    fn one_press_moves_once_while_held_and_a_second_click_zooms(cx: &mut TestAppContext) {
        let pulls: Rc<RefCell<Vec<WindowPull>>> = Rc::default();
        let seen = Rc::clone(&pulls);
        let mut grip = WindowGrip {
            pull: Rc::new(move |pull, _| seen.borrow_mut().push(pull)),
            ..WindowGrip::default()
        };
        let held = moved(Some(MouseButton::Left));
        cx.add_empty_window().update(|window, cx| {
            window.dispatch_event(PlatformInput::MouseMove(moved(None)), cx);
            grip.press(&down(1), (window, Scope::Window));
            grip.travel(&held, window);
            grip.travel(&held, window);
            grip.press(&down(1), (window, Scope::Window));
            grip.travel(&moved(None), window);
            grip.travel(&held, window);
            grip.press(&down(2), (window, Scope::Window));
            grip.travel(&held, window);
        });
        assert_eq!(pulls.take(), [WindowPull::Move, WindowPull::Zoom]);
    }

    #[gpui::test]
    fn a_window_that_does_not_zoom_moves_on_a_second_click_too(cx: &mut TestAppContext) {
        let pulls: Rc<RefCell<Vec<WindowPull>>> = Rc::default();
        let seen = Rc::clone(&pulls);
        let mut grip = WindowGrip {
            pull: Rc::new(move |pull, _| seen.borrow_mut().push(pull)),
            ..WindowGrip::default()
        };
        cx.add_empty_window().update(|window, cx| {
            window.dispatch_event(PlatformInput::MouseMove(moved(None)), cx);
            grip.press(&down(2), (window, Scope::Chat));
            grip.travel(&moved(Some(MouseButton::Left)), window);
        });
        assert_eq!(pulls.take(), [WindowPull::Move]);
    }
}
