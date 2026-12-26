use gpui::{App, AppContext as _, Entity, Window};

use crate::display::floating::anchored::popover::state::State;
use crate::foundation::opaque_debug;

#[derive(Clone)]
pub struct PopoverHandle {
    pub(super) state: Entity<State>,
}

impl PopoverHandle {
    pub fn new(cx: &mut App) -> Self {
        Self {
            state: cx.new(State::closed),
        }
    }

    pub fn open(
        &self,
        window: &mut Window,
        cx: &mut App,
    ) {
        super::open(&self.state, window, cx);
    }
}

opaque_debug!(PopoverHandle);

#[cfg(test)]
mod tests {
    use gpui::{Div, InteractiveElement as _, Styled as _, TestAppContext, div, px};

    use super::*;
    use crate::control::Button;
    use crate::display::floating::anchored::popover::Popover;
    use crate::testing::test_support::probe::open;

    fn body() -> Div {
        div()
            .debug_selector(|| "popover-body".into())
            .w(px(80.0))
            .h(px(20.0))
    }

    #[gpui::test]
    fn a_handle_opens_its_popover_without_a_click(cx: &mut TestAppContext) {
        let handle = cx.update(PopoverHandle::new);
        let held = handle.clone();
        let cx = open(cx, move |_, _| {
            Popover::new("pop", Button::new("trigger", "Open"), |_, _| body()).tracked(&held)
        });
        assert!(cx.debug_bounds("popover-body").is_none(), "closed");
        cx.update(|window, cx| handle.open(window, cx));
        cx.run_until_parked();
        assert!(cx.debug_bounds("popover-body").is_some(), "opened");
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(cx.debug_bounds("popover-body").is_none(), "closed again");
    }
}
