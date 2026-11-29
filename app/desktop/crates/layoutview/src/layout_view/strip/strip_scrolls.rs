use std::cell::RefCell;
use std::collections::BTreeMap;

use gpui::ScrollHandle;
use layout::Reach;
use protocol::PaneId;

#[derive(Default)]
pub(crate) struct StripScrolls(RefCell<BTreeMap<PaneId, ScrollHandle>>);

impl StripScrolls {
    pub(crate) fn of(
        &self,
        group: &PaneId,
    ) -> ScrollHandle {
        let mut held = self.0.borrow_mut();
        held.entry(group.clone()).or_default().clone()
    }

    pub(crate) fn reach(
        &self,
        group: &PaneId,
    ) -> Reach {
        self.0.borrow().get(group).map_or(Reach::Fixed, |tabs| {
            Reach::of(-f32::from(tabs.offset().x), f32::from(tabs.max_offset().x))
        })
    }

    pub(crate) fn retain(
        &self,
        panes: &[PaneId],
    ) {
        self.0.borrow_mut().retain(|group, _| panes.contains(group));
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Context, TestAppContext, point, px};

    use super::*;
    use crate::layout_view::LayoutView;
    use crate::test_support::{FakeSource, layout_of, open_tab, open_with, pane_id};

    fn scroll_to(
        view: &LayoutView,
        offset: f32,
        cx: &mut Context<'_, LayoutView>,
    ) {
        let tabs = view.strips.of(&pane_id("a"));
        tabs.set_offset(point(px(offset), px(0.0)));
        cx.notify();
    }

    #[gpui::test]
    fn a_tab_bar_that_overflows_says_which_way_it_can_still_move(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t0");
        let harness = open_with(cx, &layout, FakeSource::starting_at_first_tab());
        let (view, cx) = (harness.view, harness.cx);
        let reach = |cx: &gpui::VisualTestContext| {
            view.read_with(cx, |view, _| view.strip_reach(&pane_id("a")))
        };
        assert_eq!(reach(cx), Reach::Fixed, "one tab fits");
        (1..20).for_each(|tab| open_tab(&mut layout, &format!("t{tab}")));
        view.update(cx, |view, cx| view.set_tab(layout.showing("").cloned(), cx));
        cx.run_until_parked();
        let Reach::Scrolls { .. } = reach(cx) else {
            panic!("twenty tabs overflow");
        };
        for (offset, back, ahead) in [(0.0, false, true), (-100_000.0, true, false)] {
            view.update(cx, |view, cx| scroll_to(view, offset, cx));
            cx.run_until_parked();
            assert_eq!(reach(cx), Reach::Scrolls { back, ahead }, "at {offset}");
        }
    }

    #[gpui::test]
    fn a_bar_that_is_gone_is_forgotten(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t0");
        let harness = open_with(cx, &layout, FakeSource::starting_at_first_tab());
        let (view, cx) = (harness.view, harness.cx);
        view.update(cx, |view, cx| view.set_tab(None, cx));
        let held = view.read_with(cx, |view, _| view.strips.0.borrow().len());
        assert_eq!(held, 0);
    }
}
