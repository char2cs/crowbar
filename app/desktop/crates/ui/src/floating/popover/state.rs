use gpui::{Context, FocusHandle, Subscription, Window};

pub(crate) struct State {
    pub(crate) open: bool,
    pub(crate) focus: FocusHandle,
    from: Option<FocusHandle>,
    holding: Option<Subscription>,
}

impl State {
    pub(crate) fn closed(cx: &mut Context<'_, Self>) -> Self {
        Self {
            open: false,
            focus: cx.focus_handle(),
            from: None,
            holding: None,
        }
    }

    pub(super) fn opened(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.open = true;
        self.from = window.focused(cx);
        self.holding = Some(cx.on_focus_lost(window, Self::hold));
        cx.notify();
    }

    pub(super) fn closing(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Option<FocusHandle> {
        self.open = false;
        self.holding = None;
        cx.notify();
        self.from.take()
    }

    fn hold(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.focus.is_rendered(window) {
            window.focus(&self.focus, cx);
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
