use std::ops::Range;

use gpui::px;

use crate::strip_facts::span::Span;
use crate::tab_bar::TabBar;

impl TabBar {
    pub(crate) fn built_slots(
        &self,
        spans: &[Span],
    ) -> Range<usize> {
        if self.row.size.width <= px(0.0) {
            return 0..spans.len();
        }
        in_and_about(spans, self.visible_span())
    }
}

fn in_and_about(
    spans: &[Span],
    view: Span,
) -> Range<usize> {
    let margin = spans.first().map_or(0.0, |span| span.width);
    let first = spans.partition_point(|span| span.end() <= view.x - margin);
    let past = spans.partition_point(|span| span.x < view.end() + margin);
    first.min(past)..past
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::strip_facts::strip_metrics::slots;
    use crate::test_support::{open, view};

    #[test]
    fn the_slots_in_view_and_one_slot_either_side_are_built() {
        let laid = slots(100, 1120.0);
        let view = |x: f32| Span { x, width: 1120.0 };
        assert_eq!(in_and_about(&laid, view(0.0)), 0..11, "from the start");
        assert_eq!(in_and_about(&laid, view(560.0)), 4..16, "mid-strip");
        assert_eq!(in_and_about(&laid, view(10080.0)), 89..100, "at the end");
    }

    #[test]
    fn nothing_is_built_for_no_slots_and_a_view_past_them_builds_nothing() {
        assert_eq!(in_and_about(&[], view_at(0.0)), 0..0, "no slots");
        let laid = slots(3, 600.0);
        assert!(in_and_about(&laid, view_at(9_000.0)).is_empty(), "far past");
    }

    fn view_at(x: f32) -> Span {
        Span { x, width: 600.0 }
    }

    fn built_slots(
        cx: &mut gpui::VisualTestContext,
        of: usize,
    ) -> Vec<usize> {
        let selector = |index: usize| -> &'static str {
            Box::leak(format!("tab-slot-{index}").into_boxed_str())
        };
        (0..of)
            .filter(|index| cx.debug_bounds(selector(*index)).is_some())
            .collect()
    }

    fn in_view(
        bar: &gpui::Entity<TabBar>,
        cx: &gpui::VisualTestContext,
    ) -> usize {
        let width = bar.read_with(cx, |bar, _| bar.strip_width());
        let fits =
            |count: &u16| f32::from(*count) * crate::strip_facts::strip_metrics::SLOT_MIN < width;
        (0..u16::MAX).take_while(fits).count()
    }

    fn two_hundred_tabs() -> Vec<crate::tab::TabView> {
        (1..=200).map(|id| view(id, &["a"])).collect()
    }

    #[gpui::test]
    fn a_long_strip_builds_only_the_slots_in_and_about_view(cx: &mut TestAppContext) {
        let harness = open(cx, two_hundred_tabs(), 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let built = built_slots(cx, 200);
        assert_eq!(built.first(), Some(&0), "the first is in view");
        assert!(
            built.len() <= in_view(&bar, cx) + 3,
            "{} of 200 built",
            built.len()
        );
        let (before, offset) = bar.read_with(cx, |bar, _| {
            (bar.scroll.max_offset().x, bar.scroll.offset())
        });
        bar.update(cx, |bar, cx| {
            bar.scroll.set_offset(gpui::point(-before, offset.y));
            cx.notify();
        });
        cx.run_until_parked();
        let built = built_slots(cx, 200);
        assert_eq!(built.last(), Some(&199), "the last is in view at the end");
        assert!(
            built.len() <= in_view(&bar, cx) + 3,
            "{} of 200 built",
            built.len()
        );
        let after = bar.read_with(cx, |bar, _| bar.scroll.max_offset().x);
        assert_eq!(
            before, after,
            "the strip is as long as with every slot built"
        );
    }

    #[gpui::test]
    fn wheeling_the_strip_builds_the_slots_it_brings_into_view(cx: &mut TestAppContext) {
        let harness = open(cx, two_hundred_tabs(), 1);
        let cx = harness.cx;
        let wheel = gpui::ScrollEvent {
            position: gpui::point(px(300.0), px(21.0)),
            delta: gpui::ScrollDelta::Pixels(gpui::point(px(-5000.0), px(0.0))),
            ..gpui::ScrollEvent::default()
        };
        cx.simulate_event(wheel);
        cx.run_until_parked();
        let built = built_slots(cx, 200);
        assert!(
            !built.contains(&0),
            "the first has scrolled away: {built:?}"
        );
        assert!(built.contains(&44), "5000px is 44 slots on: {built:?}");
    }

    #[gpui::test]
    fn a_strip_opened_on_a_far_tab_builds_it(cx: &mut TestAppContext) {
        let harness = open(cx, two_hundred_tabs(), 150);
        let (bar, cx) = (harness.bar, harness.cx);
        cx.run_until_parked();
        let built = built_slots(cx, 200);
        assert!(built.contains(&149), "{built:?}");
        assert!(
            built.len() <= in_view(&bar, cx) + 3,
            "{} of 200 built",
            built.len()
        );
    }
}
