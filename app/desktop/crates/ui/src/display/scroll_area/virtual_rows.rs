use std::ops::Range;

use gpui::{
    AnyElement, App, AvailableSpace, Bounds, Element, ElementId, GlobalElementId,
    InspectorElementId, LayoutId, Pixels, Style, Window, point, px, relative, size,
};

use crate::display::scroll_area::extents::Extents;
use crate::foundation::opaque_debug;

type Build = Box<dyn Fn(Range<usize>, &mut Window, &mut App) -> Vec<AnyElement>>;

type Placed = Box<dyn FnOnce(Pixels, Bounds<Pixels>, &mut Window, &mut App)>;

pub struct VirtualRows {
    extents: Extents,
    build: Build,
    placed: Option<Placed>,
}

impl VirtualRows {
    pub fn new(
        extents: Extents,
        build: impl Fn(Range<usize>, &mut Window, &mut App) -> Vec<AnyElement> + 'static,
    ) -> Self {
        Self {
            extents,
            build: Box::new(build),
            placed: None,
        }
    }

    #[must_use]
    pub fn on_placed(
        mut self,
        placed: impl FnOnce(Pixels, Bounds<Pixels>, &mut Window, &mut App) + 'static,
    ) -> Self {
        self.placed = Some(Box::new(placed));
        self
    }
}

opaque_debug!(VirtualRows);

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
        if let Some(placed) = self.placed.take() {
            placed(bounds.top(), mask, window, cx);
        }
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

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{
        InteractiveElement as _, IntoElement as _, ParentElement as _, ScrollHandle,
        StatefulInteractiveElement as _, Styled as _, TestAppContext, VisualTestContext, div,
    };

    use super::*;
    use crate::display::scroll_area::extents::OVERSCAN;
    use crate::testing::test_support::probe::open;

    const PITCH: f32 = 40.0;
    const VIEWPORT: f32 = 400.0;
    const SEEN: usize = 10;

    type Built = Rc<RefCell<Range<usize>>>;
    type Heights = Rc<dyn Fn(usize) -> f32>;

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
        let cx = open(cx, move |_, _| {
            let rows = VirtualRows::new(extents.clone(), building(&seen, &heights));
            div()
                .id("scroller")
                .size(px(VIEWPORT))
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

    fn tall(at: usize) -> f32 {
        if at.is_multiple_of(2) {
            return 30.0;
        }
        50.0
    }

    #[gpui::test]
    fn built_rows_stack_by_measured_height_and_the_extent_follows(cx: &mut TestAppContext) {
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
}
