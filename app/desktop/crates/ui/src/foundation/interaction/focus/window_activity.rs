use std::collections::HashMap;

use gpui::{App, Global, Window, WindowId};

#[derive(Debug, Default)]
pub struct WindowActivity {
    reported: HashMap<WindowId, bool>,
    changed: Option<WindowId>,
}

impl Global for WindowActivity {}

impl WindowActivity {
    #[must_use]
    pub fn of(
        window: &Window,
        cx: &App,
    ) -> bool {
        let id = window.window_handle().window_id();
        cx.try_global::<Self>()
            .and_then(|activity| activity.reported.get(&id).copied())
            .unwrap_or_else(|| window.is_window_active())
    }

    #[must_use]
    pub fn is_reported(
        window: &Window,
        cx: &App,
    ) -> bool {
        let id = window.window_handle().window_id();
        cx.try_global::<Self>()
            .is_some_and(|activity| activity.reported.contains_key(&id))
    }

    #[must_use]
    pub fn has_just_changed(
        window: &Window,
        cx: &App,
    ) -> bool {
        let id = window.window_handle().window_id();
        cx.try_global::<Self>()
            .is_some_and(|activity| activity.changed == Some(id))
    }

    pub fn gained(
        window: WindowId,
        cx: &mut App,
    ) {
        Self::report::<true>(window, cx);
    }

    pub fn lost(
        window: WindowId,
        cx: &mut App,
    ) {
        Self::report::<false>(window, cx);
    }

    fn report<const ACTIVE: bool>(
        window: WindowId,
        cx: &mut App,
    ) {
        let known = cx
            .try_global::<Self>()
            .and_then(|held| held.reported.get(&window).copied());
        if known == Some(ACTIVE) {
            return;
        }
        let held = cx.default_global::<Self>();
        held.reported.insert(window, ACTIVE);
        held.changed = Some(window);
        cx.refresh_windows();
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, div};

    use super::*;
    use crate::testing::test_support::probe::open;

    #[gpui::test]
    fn a_report_outranks_gpui_s_own_answer(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| div());
        cx.deactivate_window();
        let unreported = cx.update(|window, cx| WindowActivity::of(window, cx));
        cx.update(|window, cx| {
            WindowActivity::gained(window.window_handle().window_id(), cx);
        });
        let reported = cx.update(|window, cx| WindowActivity::of(window, cx));
        assert_eq!((unreported, reported), (false, true));
        assert!(cx.update(|window, cx| WindowActivity::is_reported(window, cx)));
    }

    fn changed_in(
        window: gpui::WindowHandle<gpui::Empty>,
        cx: &mut TestAppContext,
    ) -> bool {
        let found = window.update(cx, |_, window, cx| {
            WindowActivity::has_just_changed(window, cx)
        });
        found.unwrap_or_default()
    }

    #[gpui::test]
    fn only_the_window_whose_report_changed_has_just_changed(cx: &mut TestAppContext) {
        let first = cx.add_window(|_, _| gpui::Empty);
        let second = cx.add_window(|_, _| gpui::Empty);
        cx.update(|cx| WindowActivity::gained(first.window_id(), cx));
        assert_eq!(
            (changed_in(first, cx), changed_in(second, cx)),
            (true, false)
        );
        cx.update(|cx| WindowActivity::lost(second.window_id(), cx));
        assert_eq!(
            (changed_in(first, cx), changed_in(second, cx)),
            (false, true)
        );
    }

    #[gpui::test]
    fn a_report_that_changes_nothing_wakes_no_observer(cx: &mut TestAppContext) {
        let window = cx.add_window(|_, _| gpui::Empty);
        let woken = std::rc::Rc::new(std::cell::Cell::new(0));
        let counted = std::rc::Rc::clone(&woken);
        cx.update(|cx| {
            cx.observe_global::<WindowActivity>(move |_| counted.set(counted.get() + 1))
                .detach();
        });
        for _ in 0..2 {
            cx.update(|cx| WindowActivity::gained(window.window_id(), cx));
        }
        cx.run_until_parked();
        assert_eq!(woken.get(), 1, "the second report told nobody anything new");
    }
}
