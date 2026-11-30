use gpui::{
    AnyElement, App, Bounds, ContentMask, Element, ElementId, GlobalElementId, InspectorElementId,
    IntoElement, LayoutId, Pixels, ScrollHandle, Window, point,
};

pub(crate) struct BeneathStack {
    list: AnyElement,
    viewport: ScrollHandle,
    covered: Pixels,
}

impl BeneathStack {
    pub(crate) fn new(
        list: impl IntoElement,
        viewport: &ScrollHandle,
        covered: Pixels,
    ) -> Self {
        Self {
            list: list.into_any_element(),
            viewport: viewport.clone(),
            covered,
        }
    }

    fn mask(&self) -> ContentMask<Pixels> {
        ContentMask {
            bounds: uncovered(self.viewport.bounds(), self.covered),
        }
    }
}

fn uncovered(
    viewport: Bounds<Pixels>,
    covered: Pixels,
) -> Bounds<Pixels> {
    let top_left = point(viewport.left(), viewport.top() + covered);
    Bounds::from_corners(top_left, viewport.bottom_right())
}

impl Element for BeneathStack {
    type RequestLayoutState = ();
    type PrepaintState = ();

    fn id(&self) -> Option<ElementId> {
        None
    }

    fn source_location(&self) -> Option<&'static core::panic::Location<'static>> {
        None
    }

    fn request_layout(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        window: &mut Window,
        cx: &mut App,
    ) -> (LayoutId, ()) {
        (self.list.request_layout(window, cx), ())
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut (),
        window: &mut Window,
        cx: &mut App,
    ) {
        window.with_content_mask(Some(self.mask()), |window| {
            self.list.prepaint(window, cx);
        });
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut (),
        (): &mut (),
        window: &mut Window,
        cx: &mut App,
    ) {
        window.with_content_mask(Some(self.mask()), |window| {
            self.list.paint(window, cx);
        });
    }
}

#[cfg(test)]
mod tests {
    use gpui::{px, size};

    use super::*;

    #[test]
    fn only_what_is_under_the_stack_is_taken_off_the_top_of_the_viewport() {
        let viewport = Bounds::new(point(px(10.0), px(20.0)), size(px(100.0), px(200.0)));
        let cases = [(0.0, 20.0, 200.0), (27.0, 47.0, 173.0)];
        for (covered, top, height) in cases {
            let want = Bounds::new(point(px(10.0), px(top)), size(px(100.0), px(height)));
            assert_eq!(uncovered(viewport, px(covered)), want, "{covered}");
        }
    }
}
