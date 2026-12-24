use gpui::{Pixels, Point, px};

use crate::strip::span::Span;
use crate::strip::strip_metrics::{
    DETACH_DISTANCE, TABS_TAIL, as_float, edge_scroll_step, slot_width, slots,
};
use crate::tab_bar::TabBar;

impl TabBar {
    pub(crate) fn strip_left(&self) -> Pixels {
        let (padding, _) = self.sidebar.padding();
        let (toggle, _) = self.sidebar.toggle_widths();
        self.row.origin.x + px(padding + toggle)
    }

    pub(crate) fn detaches(
        &self,
        pointer: Point<Pixels>,
    ) -> bool {
        let row = self.row;
        let across = beyond(pointer.x, row.left(), row.right());
        let down = beyond(pointer.y, row.top(), row.bottom());
        across.max(down) >= px(DETACH_DISTANCE)
    }

    pub(crate) fn edge_step(
        &self,
        pointer: Point<Pixels>,
    ) -> f32 {
        let strip = Span {
            x: f32::from(self.strip_left()),
            width: self.strip_width(),
        };
        edge_scroll_step(f32::from(pointer.x), strip)
    }

    pub(crate) fn reveal_active(&mut self) {
        if self.row.size.width <= px(0.0) {
            return;
        }
        let Some(index) = self.reveal.take() else {
            return;
        };
        let Some(span) = self.slot_spans().get(index).copied() else {
            return;
        };
        let mut offset = self.scroll.offset();
        let shown = -f32::from(offset.x);
        let to = shown.min(span.x).max(span.end() - self.strip_width());
        offset.x = px(-to.max(0.0));
        self.scroll.set_offset(offset);
    }

    pub(crate) fn keep_scroll_in_range(&self) {
        if self.row.size.width <= px(0.0) {
            return;
        }
        let slot = slot_width(self.tabs.len(), self.strip_width());
        let furthest = (slot * as_float(self.tabs.len()) - self.strip_width()).max(0.0);
        let mut offset = self.scroll.offset();
        offset.x = offset.x.clamp(px(-furthest), px(0.0));
        self.scroll.set_offset(offset);
    }

    pub(crate) fn strip_width(&self) -> f32 {
        let (left, right) = self.sidebar.padding();
        let (lead, trail) = self.sidebar.toggle_widths();
        let taken = left + right + lead + trail + TABS_TAIL;
        (f32::from(self.row.size.width) - taken).max(0.0)
    }

    pub(crate) fn slot_spans(&self) -> Vec<Span> {
        slots(self.tabs.len(), self.strip_width())
    }
}

fn beyond(
    value: Pixels,
    low: Pixels,
    high: Pixels,
) -> Pixels {
    (low - value).max(value - high).max(px(0.0))
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::strip::strip_metrics::LIGHTS_PADDING;
    use crate::tab_bar::TabBar;
    use crate::tab_bar::slots::sidebar_state::SidebarState;
    use crate::test_support::{open, view};

    fn measured(bar: &TabBar) -> (f32, f32) {
        let (left, width) = (f32::from(bar.row.origin.x), f32::from(bar.row.size.width));
        (
            f32::from(bar.strip_left()) - left,
            bar.strip_width() - width,
        )
    }

    fn sixth_in_strip(bar: &TabBar) -> (f32, f32, f32) {
        let span = bar.slot_spans()[5];
        let shown = -f32::from(bar.scroll.offset().x);
        (span.x - shown, span.end() - shown, bar.strip_width())
    }

    #[gpui::test]
    fn the_active_tab_stays_in_view_when_the_strip_narrows(cx: &mut TestAppContext) {
        let tabs = (1..=6).map(|id| view(id, &["a"])).collect();
        let harness = open(cx, tabs, 6);
        let (bar, cx) = (harness.bar, harness.cx);
        for width in [1400.0, 500.0, 300.0] {
            cx.simulate_resize(gpui::size(px(width), px(400.0)));
            cx.run_until_parked();
            let (from, to, strip) = bar.read_with(cx, |bar, _| sixth_in_strip(bar));
            assert!(
                from >= 0.0 && to <= strip + 0.5,
                "at {width}: {from}..{to} of {strip}"
            );
        }
    }

    #[gpui::test]
    fn the_strip_starts_after_the_padding_and_the_leading_toggle(cx: &mut TestAppContext) {
        let harness = open(cx, vec![view(1, &["a"])], 1);
        let (bar, cx) = (harness.bar, harness.cx);
        let lights = LIGHTS_PADDING;
        let cases = [
            (SidebarState::Open, -3.0, -3.0 + 8.0),
            (SidebarState::ClosedLeft, lights + 42.0, lights + 8.0 + 42.0),
            (SidebarState::OpenRight, lights, lights - 9.0),
            (SidebarState::ClosedRight, lights, lights + 20.0 + 34.0),
        ];
        for (state, start, taken) in cases {
            bar.update(cx, |bar, cx| bar.set_sidebar(state, cx));
            cx.run_until_parked();
            let (from, width) = bar.read_with(cx, |bar, _| measured(bar));
            assert_eq!(from, start, "{state:?}");
            assert_eq!(width, -taken - 6.0, "{state:?}");
        }
    }
}
