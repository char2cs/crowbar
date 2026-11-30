use std::ops::Range;
use std::rc::Rc;

use gpui::{
    AnyElement, App, AvailableSpace, Bounds, Element, ElementId, GlobalElementId,
    InspectorElementId, LayoutId, Pixels, Style, Window, point, px, relative, size,
};

const OVERSCAN: usize = 2;
const DROP_REACH: f32 = 76.0;

type Build = Box<dyn Fn(Range<usize>, &mut Window, &mut App) -> Vec<AnyElement>>;

pub(super) fn shown_range(
    tops: &[f32],
    top: f32,
    bottom: f32,
) -> Range<usize> {
    let lines = tops.len().saturating_sub(1);
    let first = tops
        .partition_point(|&at| at <= top - DROP_REACH)
        .saturating_sub(1);
    let end = tops.partition_point(|&at| at < bottom);
    let first = first.saturating_sub(OVERSCAN).min(lines);
    first..(end + OVERSCAN).clamp(first, lines)
}

pub(super) struct RowWindow {
    tops: Rc<[f32]>,
    build: Build,
}

impl RowWindow {
    pub(super) fn new(
        tops: Rc<[f32]>,
        build: impl Fn(Range<usize>, &mut Window, &mut App) -> Vec<AnyElement> + 'static,
    ) -> Self {
        Self {
            tops,
            build: Box::new(build),
        }
    }

    fn height(&self) -> Pixels {
        px(self.tops.last().copied().unwrap_or(0.0))
    }
}

impl Element for RowWindow {
    type RequestLayoutState = ();
    type PrepaintState = Vec<AnyElement>;

    fn id(&self) -> Option<ElementId> {
        Some("overview-tail".into())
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
        let mut style = Style::default();
        style.size.width = relative(1.0).into();
        style.size.height = self.height().into();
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
        let top = f32::from(mask.top() - bounds.top());
        let bottom = f32::from(mask.bottom() - bounds.top());
        let range = shown_range(&self.tops, top, bottom);
        let mut lines = (self.build)(range.clone(), window, cx);
        let ends = self.tops.iter().skip(range.start + 1);
        let spans = self.tops.iter().skip(range.start).zip(ends);
        for (line, (&from, &to)) in lines.iter_mut().zip(spans) {
            let corner = bounds.origin + point(px(0.0), px(from));
            let room = size(
                AvailableSpace::Definite(bounds.size.width),
                AvailableSpace::Definite(px(to - from)),
            );
            line.layout_as_root(room, window, cx);
            line.prepaint_at(corner, window, cx);
        }
        lines
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut Self::RequestLayoutState,
        lines: &mut Self::PrepaintState,
        window: &mut Window,
        cx: &mut App,
    ) {
        for line in lines {
            line.paint(window, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{IntoElement as _, ParentElement as _, Styled as _, TestAppContext, div};

    use super::*;
    use crate::test_support::mount;

    const MANY: u16 = 500;
    const PITCH: f32 = 40.0;
    const VIEWPORT: f32 = 400.0;
    const SEEN: usize = 10;

    type Case = (f32, f32, Range<usize>);

    fn tops() -> Vec<f32> {
        (0..=MANY).map(|line| f32::from(line) * PITCH).collect()
    }

    #[test]
    fn only_the_lines_on_screen_are_in_range() {
        const CASES: &[Case] = &[
            (0.0, 400.0, 0..12),
            (4000.0, 4400.0, 96..112),
            (19_600.0, 20_000.0, 486..500),
            (-900.0, -500.0, 0..2),
            (30_000.0, 30_400.0, 498..500),
        ];
        let tops = tops();
        for (top, bottom, wanted) in CASES {
            let shown = shown_range(&tops, *top, *bottom);
            assert_eq!(&shown, wanted, "{top}..{bottom}");
        }
        assert_eq!(shown_range(&[0.0], 0.0, 400.0), 0..0, "nothing listed");
    }

    fn counting(built: &Rc<Cell<usize>>) -> RowWindow {
        let seen = Rc::clone(built);
        RowWindow::new(tops().into(), move |range, _, _| {
            seen.set(range.len());
            range.map(|_| div().into_any_element()).collect()
        })
    }

    #[gpui::test]
    fn only_the_lines_on_screen_are_built(cx: &mut TestAppContext) {
        let built = Rc::new(Cell::new(0));
        let seen = Rc::clone(&built);
        mount(cx, move |_, _| {
            let window = counting(&seen);
            div()
                .h(px(VIEWPORT))
                .overflow_hidden()
                .flex()
                .flex_col()
                .child(window)
        });
        let most = SEEN + 2 * OVERSCAN + 2;
        assert!(built.get() > 0 && built.get() <= most, "{}", built.get());
    }
}
