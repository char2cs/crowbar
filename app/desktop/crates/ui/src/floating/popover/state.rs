use gpui::{Context, FocusHandle};

#[derive(Debug)]
pub(crate) struct State {
    pub(crate) open: bool,
    pub(crate) focus: FocusHandle,
}

impl State {
    pub(crate) fn closed(cx: &mut Context<'_, Self>) -> Self {
        Self {
            open: false,
            focus: cx.focus_handle(),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, TestAppContext};

    use super::*;

    #[gpui::test]
    fn a_popover_starts_closed(cx: &mut TestAppContext) {
        let state = cx.update(|cx| cx.new(State::closed));
        assert!(!state.read_with(cx, |state, _| state.open));
    }
}
