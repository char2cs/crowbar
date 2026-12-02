mod extents;

use std::ops::Range;

use gpui::{
    AnyElement, App, AvailableSpace, Bounds, Element, ElementId, GlobalElementId,
    InspectorElementId, LayoutId, Pixels, ScrollHandle, Style, Window, point, px, relative, size,
};

pub(crate) use extents::Extents;

type Build = Box<dyn Fn(Range<usize>, &mut Window, &mut App) -> Vec<AnyElement>>;

pub(crate) struct VirtualRows {
    extents: Extents,
    build: Build,
}

impl VirtualRows {
    pub(crate) fn new(
        extents: Extents,
        build: impl Fn(Range<usize>, &mut Window, &mut App) -> Vec<AnyElement> + 'static,
    ) -> Self {
        Self {
            extents,
            build: Box::new(build),
        }
    }
}

impl Element for VirtualRows {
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
        let mut style = Style::default();
        style.size.width = relative(1.0).into();
        style.size.height = px(self.extents.height()).into();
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
        let range = self.extents.range(top, bottom);
        let mut at = self.extents.top_of(range.start);
        let mut lines = (self.build)(range, window, cx);
        let room = size(
            AvailableSpace::Definite(bounds.size.width),
            AvailableSpace::MinContent,
        );
        for line in &mut lines {
            let measured = line.layout_as_root(room, window, cx);
            let corner = bounds.origin + point(px(0.0), px(at));
            line.prepaint_at(corner, window, cx);
            at += f32::from(measured.height);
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

#[cfg_attr(not(test), expect(dead_code, reason = "the list panels use it"))]
pub(crate) fn reveal(
    handle: &ScrollHandle,
    extents: &Extents,
    index: usize,
    covered: Pixels,
) {
    let view = f32::from(handle.bounds().size.height);
    let scrolled = -f32::from(handle.offset().y);
    let covered = f32::from(covered);
    let (top, bottom) = (extents.top_of(index), extents.top_of(index + 1));
    let target = if top < scrolled + covered {
        top - covered
    } else if bottom > scrolled + view {
        bottom - view
    } else {
        return;
    };
    let furthest = (extents.height() - view).max(0.0);
    let offset = handle.offset();
    handle.set_offset(point(offset.x, px(-target.clamp(0.0, furthest))));
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{
        InteractiveElement as _, IntoElement as _, ParentElement as _, ScrollHandle,
        StatefulInteractiveElement as _, Styled as _, TestAppContext, VisualTestContext, div,
    };

    use super::extents::OVERSCAN;
    use super::*;
    use crate::test_support::mount;

    const PITCH: f32 = 40.0;
    const VIEWPORT: f32 = 400.0;
    const SEEN: usize = 10;

    type Built = Rc<RefCell<Range<usize>>>;
    type Heights = Rc<dyn Fn(usize) -> f32>;
    type Reveal = (&'static str, f32, f32, usize, f32);

    fn row(
        index: usize,
        height: f32,
    ) -> AnyElement {
        div()
            .debug_selector(move || format!("row-{index}"))
            .w_full()
            .h(px(height))
            .into_any_element()
    }

    fn building(
        seen: &Built,
        heights: &Heights,
    ) -> impl Fn(Range<usize>, &mut Window, &mut App) -> Vec<AnyElement> + 'static {
        let (seen, heights) = (Rc::clone(seen), Rc::clone(heights));
        move |range, _, _| {
            seen.replace(range.clone());
            range.map(|at| row(at, heights(at))).collect()
        }
    }

    fn scroller<'a>(
        cx: &'a mut TestAppContext,
        handle: &ScrollHandle,
        (extents, heights): (Extents, Heights),
    ) -> (&'a mut VisualTestContext, Built) {
        let built = Built::default();
        let (seen, handle) = (Rc::clone(&built), handle.clone());
        let cx = mount(cx, move |_, _| {
            let rows = VirtualRows::new(extents.clone(), building(&seen, &heights));
            div()
                .id("scroller")
                .h(px(VIEWPORT))
                .overflow_y_scroll()
                .track_scroll(&handle)
                .child(rows)
        });
        (cx, built)
    }

    fn uniform(count: usize) -> (Extents, Heights) {
        let extents = Extents::Uniform {
            pitch: PITCH,
            count,
        };
        (extents, Rc::new(|_| PITCH))
    }

    fn top(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Pixels {
        cx.debug_bounds(selector).expect(selector).top()
    }

    #[gpui::test]
    fn a_hundred_thousand_uniform_rows_build_only_those_on_screen(cx: &mut TestAppContext) {
        let handle = ScrollHandle::new();
        let (cx, built) = scroller(cx, &handle, uniform(100_000));
        let range = built.borrow().clone();
        assert_eq!(range.start, 0);
        assert!(!range.is_empty(), "something is built");
        assert!(range.len() <= SEEN + 2 * OVERSCAN + 2, "{range:?}");
        assert!(cx.debug_bounds("row-0").is_some());
        assert!(cx.debug_bounds("row-99999").is_none(), "far below");
        assert_eq!(handle.max_offset().y, px(100_000.0 * PITCH - VIEWPORT));
    }

    #[gpui::test]
    fn an_offset_far_down_builds_the_rows_there_at_their_own_top(cx: &mut TestAppContext) {
        let handle = ScrollHandle::new();
        handle.set_offset(point(px(0.0), px(-60_000.0 * PITCH)));
        let (cx, built) = scroller(cx, &handle, uniform(100_000));
        let range = built.borrow().clone();
        assert!(range.contains(&60_000), "{range:?}");
        assert!(range.len() <= SEEN + 2 * OVERSCAN + 2 + 2, "{range:?}");
        assert!(
            cx.debug_bounds("row-0").is_none(),
            "the first rows are not built"
        );
        let view = cx.debug_bounds("probe").expect("the view").top();
        assert_eq!(
            top(cx, "row-60000"),
            view,
            "the row at the offset is at the top"
        );
        assert_eq!(top(cx, "row-60003") - view, px(3.0 * PITCH));
    }

    #[gpui::test]
    fn built_rows_stack_by_measured_height_and_the_extent_follows(cx: &mut TestAppContext) {
        let tall = |at: usize| if at.is_multiple_of(2) { 30.0 } else { 50.0 };
        let tops = (0..=20).scan(0.0, |sum, at| {
            let top = *sum;
            *sum += tall(at);
            Some(top)
        });
        let extents = Extents::Stacked(tops.collect());
        let handle = ScrollHandle::new();
        let (cx, _) = scroller(cx, &handle, (extents, Rc::new(tall)));
        let first = top(cx, "row-0");
        assert_eq!(top(cx, "row-1") - first, px(30.0));
        assert_eq!(top(cx, "row-2") - first, px(80.0));
        assert_eq!(top(cx, "row-3") - first, px(110.0));
        assert_eq!(handle.max_offset().y, px(800.0 - VIEWPORT));
    }

    #[gpui::test]
    fn a_row_measuring_otherwise_than_declared_moves_the_ones_after_it(cx: &mut TestAppContext) {
        let handle = ScrollHandle::new();
        let (extents, _) = uniform(20);
        let (cx, _) = scroller(cx, &handle, (extents, Rc::new(|_| 25.0)));
        let first = top(cx, "row-0");
        assert_eq!(top(cx, "row-1") - first, px(25.0));
        assert_eq!(top(cx, "row-4") - first, px(100.0));
    }

    #[gpui::test]
    fn reveal_moves_the_view_the_least_that_shows_the_row(cx: &mut TestAppContext) {
        const CASES: &[Reveal] = &[
            (
                "below the view: bottom to the bottom edge",
                0.0,
                0.0,
                50,
                1640.0,
            ),
            (
                "above the view: top to the top edge",
                4000.0,
                0.0,
                20,
                800.0,
            ),
            ("inside the view: nothing moves", 800.0, 0.0, 22, 800.0),
            ("under the stack: top just below it", 800.0, 60.0, 20, 740.0),
            ("under the stack, row zero: clamped", 0.0, 60.0, 0, 0.0),
            ("the very last row: clamped", 0.0, 0.0, 999, 39_600.0),
            ("beyond the rows: the end", 0.0, 0.0, 5000, 39_600.0),
        ];
        let handle = ScrollHandle::new();
        let (extents, heights) = uniform(1000);
        let (_, _) = scroller(cx, &handle, (extents.clone(), heights));
        for (what, scrolled, covered, index, wanted) in CASES {
            handle.set_offset(point(px(0.0), px(-scrolled)));
            reveal(&handle, &extents, *index, px(*covered));
            assert_eq!(handle.offset().y, px(-wanted), "{what}");
        }
    }
}
