use std::ops::Range;

use gpui::{
    AnyElement, App, AvailableSpace, Bounds, Element, ElementId, GlobalElementId,
    InspectorElementId, LayoutId, Pixels, Style, Window, point, px, size,
};

type Build = Box<dyn Fn(usize, &mut Window, &mut App) -> AnyElement>;

pub(super) struct MarkStrip {
    pitch: f32,
    count: usize,
    build: Build,
}

impl MarkStrip {
    pub(super) fn new(
        pitch: f32,
        count: usize,
        build: impl Fn(usize, &mut Window, &mut App) -> AnyElement + 'static,
    ) -> Self {
        Self {
            pitch,
            count,
            build: Box::new(build),
        }
    }

    fn seen(
        &self,
        (from, to): (Pixels, Pixels),
    ) -> Range<usize> {
        let first = tiles((f32::from(from) / self.pitch).ceil()).min(self.count);
        let last = tiles(f32::from(to) / self.pitch).min(self.count);
        first..last
    }
}

pub(super) fn tiles(room: f32) -> usize {
    std::iter::successors(Some(room), |left| Some(left - 1.0))
        .take_while(|left| *left >= 1.0)
        .count()
}

impl Element for MarkStrip {
    type RequestLayoutState = ();
    type PrepaintState = Vec<AnyElement>;

    fn id(&self) -> Option<ElementId> {
        None
    }

    fn source_location(&self) -> Option<&'static std::panic::Location<'static>> {
        None
    }

    fn request_layout(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        window: &mut Window,
        cx: &mut App,
    ) -> (LayoutId, Self::RequestLayoutState) {
        let width = (0..self.count).fold(0.0, |width, _| width + self.pitch);
        let mut style = Style::default();
        style.size.width = px(width).into();
        style.size.height = px(self.pitch).into();
        style.flex_shrink = 0.0;
        (window.request_layout(style, [], cx), ())
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        (): &mut Self::RequestLayoutState,
        window: &mut Window,
        cx: &mut App,
    ) -> Self::PrepaintState {
        let mask = window.content_mask().bounds;
        let range = self.seen((mask.left() - bounds.left(), mask.right() - bounds.left()));
        let room = size(
            AvailableSpace::Definite(px(self.pitch)),
            AvailableSpace::Definite(px(self.pitch)),
        );
        let first = (0..range.start).fold(0.0, |at, _| at + self.pitch);
        let pitch = self.pitch;
        let places = std::iter::successors(Some(first), move |at| Some(at + pitch));
        range
            .zip(places)
            .map(|(index, at)| {
                let mut mark = (self.build)(index, window, cx);
                mark.layout_as_root(room, window, cx);
                mark.prepaint_at(bounds.origin + point(px(at), px(0.0)), window, cx);
                mark
            })
            .collect()
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut Self::RequestLayoutState,
        marks: &mut Self::PrepaintState,
        window: &mut Window,
        cx: &mut App,
    ) {
        for mark in marks {
            mark.paint(window, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{IntoElement as _, div};

    use super::*;

    #[test]
    fn only_the_marks_wholly_under_the_clip_are_seen() {
        let strip = MarkStrip::new(26.0, 500, |_, _, _| div().into_any_element());
        let cases = [
            ((0.0, 100.0), 0..3),
            ((-10.0, 52.0), 0..2),
            ((60.0, 130.0), 3..5),
            ((12_974.0, 14_000.0), 499..500),
        ];
        for ((from, to), seen) in cases {
            assert_eq!(strip.seen((px(from), px(to))), seen, "{from}..{to}");
        }
    }
}
