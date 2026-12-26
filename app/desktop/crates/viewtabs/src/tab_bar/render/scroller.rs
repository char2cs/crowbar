use std::ops::Range;
use std::time::Instant;

use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, Window, div, px,
};
use ui::Motion;

use crate::strip::span::Span;
use crate::strip::strip_metrics::{FLARE_BLEED, TABS_TAIL};
use crate::tab_bar::TabBar;

impl TabBar {
    pub(super) fn scroller(
        &self,
        (now, motion): (Instant, Motion),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let scale = window.scale_factor();
        let spans = self.slot_spans();
        let built = self.built_slots(&spans);
        let (lead, tail) = unbuilt_widths(&spans, &built, scale);
        let slots: Vec<AnyElement> = self
            .tabs
            .iter()
            .enumerate()
            .zip(&spans)
            .skip(built.start)
            .take(built.len())
            .map(|((index, tab), span)| {
                let dx = self.shift(index, tab.id, (now, motion));
                self.slot(index, (span.on_device_pixels(scale), dx), (window, cx))
            })
            .collect();
        div()
            .id("tab-scroller")
            .flex()
            .min_w_0()
            .h_full()
            .ml(px(self.sidebar.padding().0.min(0.0) - FLARE_BLEED))
            .mr(px(self.sidebar.padding().1.min(0.0) - TABS_TAIL))
            .px(px(FLARE_BLEED))
            .overflow_x_scroll()
            .track_scroll(&self.scroll)
            .children(spacer(lead))
            .children(slots)
            .children(spacer(tail))
    }
}

fn unbuilt_widths(
    spans: &[Span],
    built: &Range<usize>,
    scale: f32,
) -> (f32, f32) {
    let snapped = |index: usize| spans.get(index).map(|span| span.on_device_pixels(scale));
    let Some(last) = built.len().checked_sub(1).map(|len| built.start + len) else {
        return (0.0, 0.0);
    };
    let (Some(first), Some(last), Some(end)) = (
        snapped(built.start),
        snapped(last),
        spans.len().checked_sub(1).and_then(snapped),
    ) else {
        return (0.0, 0.0);
    };
    (first.x, end.end() - last.end())
}

fn spacer(width: f32) -> Option<gpui::Div> {
    (width > 0.0).then(|| div().flex_none().w(px(width)).h_full())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn span(
        x: f32,
        width: f32,
    ) -> Span {
        Span { x, width }
    }

    #[test]
    fn the_unbuilt_ends_are_the_widths_outside_the_built_slots() {
        let spans = [span(0.0, 100.0), span(100.0, 100.0), span(200.0, 100.0)];
        let cases = [
            (0..3, (0.0, 0.0)),
            (1..2, (100.0, 100.0)),
            (1..3, (100.0, 0.0)),
            (0..1, (0.0, 200.0)),
            (1..1, (0.0, 0.0)),
        ];
        for (built, widths) in cases {
            assert_eq!(unbuilt_widths(&spans, &built, 1.0), widths, "{built:?}");
        }
        assert_eq!(unbuilt_widths(&[], &(0..0), 1.0), (0.0, 0.0), "no slots");
    }

    #[test]
    fn a_spacer_exists_only_for_a_positive_width() {
        let cases = [(0.0, false), (-3.0, false), (12.0, true)];
        for (width, present) in cases {
            assert_eq!(spacer(width).is_some(), present, "{width}");
        }
    }
}
