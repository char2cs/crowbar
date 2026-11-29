use gpui::{
    AnyElement, App, Bounds, ContentMask, Element, ElementId, GlobalElementId, InspectorElementId,
    IntoElement, LayoutId, Pixels, Window, point,
};

pub(super) struct LightsClip {
    from: Pixels,
    child: AnyElement,
}

impl LightsClip {
    pub(super) fn new(
        from: Pixels,
        child: impl IntoElement,
    ) -> Self {
        Self {
            from,
            child: child.into_any_element(),
        }
    }

    fn mask(
        &self,
        window: &Window,
    ) -> ContentMask<Pixels> {
        let size = window.viewport_size();
        let corner = point(self.from, Pixels::ZERO);
        let end = point(size.width, size.height);
        ContentMask {
            bounds: Bounds::from_corners(corner, end),
        }
    }
}

impl Element for LightsClip {
    type RequestLayoutState = ();
    type PrepaintState = ();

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
        (self.child.request_layout(window, cx), ())
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut Self::RequestLayoutState,
        window: &mut Window,
        cx: &mut App,
    ) -> Self::PrepaintState {
        let mask = self.mask(window);
        window.with_content_mask(Some(mask), |window| {
            self.child.prepaint(window, cx);
        });
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        (): &mut Self::RequestLayoutState,
        (): &mut Self::PrepaintState,
        window: &mut Window,
        cx: &mut App,
    ) {
        let mask = self.mask(window);
        window.with_content_mask(Some(mask), |window| self.child.paint(window, cx));
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{
        ClickEvent, Context, InteractiveElement, Modifiers, ParentElement, Render,
        StatefulInteractiveElement, Styled, TestAppContext, div, px,
    };

    use super::*;

    struct Shifted {
        clicks: Rc<RefCell<Vec<f32>>>,
    }

    fn record(clicks: Rc<RefCell<Vec<f32>>>) -> impl Fn(&ClickEvent, &mut Window, &mut App) {
        move |event, _, _| clicks.borrow_mut().push(f32::from(event.position().x))
    }

    impl Render for Shifted {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let tab = div()
                .id("tab")
                .w(px(200.0))
                .h(px(20.0))
                .on_click(record(Rc::clone(&self.clicks)));
            let clipped = LightsClip::new(px(76.0), tab);
            div().relative().left(px(-40.0)).child(clipped)
        }
    }

    #[gpui::test]
    fn what_slid_under_the_lights_takes_no_click(cx: &mut TestAppContext) {
        let clicks = Rc::new(RefCell::new(Vec::new()));
        let shared = Rc::clone(&clicks);
        let (_, cx) = cx.add_window_view(|_, _| Shifted { clicks: shared });
        cx.run_until_parked();
        for x in [30.0, 75.0, 77.0, 150.0] {
            cx.simulate_click(point(px(x), px(10.0)), Modifiers::none());
        }
        assert_eq!(*clicks.borrow(), vec![77.0, 150.0]);
    }
}
