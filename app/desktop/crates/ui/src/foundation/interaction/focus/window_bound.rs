use gpui::{Subscription, Window, WindowId};

#[derive(Default)]
pub struct WindowBound {
    window: Option<WindowId>,
    subscriptions: Vec<Subscription>,
}

impl WindowBound {
    #[must_use]
    pub fn moved(
        &self,
        window: &Window,
    ) -> bool {
        self.window != Some(window.window_handle().window_id())
    }

    pub fn hold(
        &mut self,
        window: &Window,
        subscriptions: Vec<Subscription>,
    ) {
        self.window = Some(window.window_handle().window_id());
        self.subscriptions = subscriptions;
    }
}

impl std::fmt::Debug for WindowBound {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("WindowBound")
            .field("window", &self.window)
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;

    use super::*;

    fn keeping(
        held: Rc<()>,
        window: &Window,
    ) -> Subscription {
        window.observe_window_appearance(move |_, _| {
            let _ = &held;
        })
    }

    #[gpui::test]
    fn bindings_belong_to_the_window_they_were_held_in_and_go_when_replaced(
        cx: &mut TestAppContext
    ) {
        let heard = Rc::new(());
        let first = cx
            .add_empty_window()
            .update(|window, _| window.window_handle());
        let second = cx
            .add_empty_window()
            .update(|window, _| window.window_handle());
        let mut bound = WindowBound::default();
        let held = first.update(cx, |_, window, _| {
            let unbound = bound.moved(window);
            bound.hold(window, vec![keeping(Rc::clone(&heard), window)]);
            (unbound, bound.moved(window))
        });
        assert_eq!(held.ok(), Some((true, false)), "unbound, then held there");
        let elsewhere = second.update(cx, |_, window, _| {
            let moved = bound.moved(window);
            bound.hold(window, Vec::new());
            moved
        });
        assert_eq!(elsewhere.ok(), Some(true), "another window");
        assert_eq!(
            Rc::strong_count(&heard),
            1,
            "the first window's binding went"
        );
    }
}
