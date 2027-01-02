use gpui::{
    AnyElement, App, Bounds, Element, ElementId, GlobalElementId, InspectorElementId, IntoElement,
    LayoutId, Pixels, Window,
};

pub(super) struct Growing {
    child: AnyElement,
    size: f32,
}

impl Growing {
    pub(super) fn new(
        child: impl IntoElement,
        size: f32,
    ) -> Self {
        Self {
            child: child.into_any_element(),
            size,
        }
    }

    fn sized<R>(
        &mut self,
        window: &mut Window,
        draw: impl FnOnce(&mut AnyElement, &mut Window) -> R,
    ) -> R {
        let rem = window.rem_size() * self.size;
        window.with_rem_size(Some(rem), |window| draw(&mut self.child, window))
    }
}

impl Element for Growing {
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
    ) -> (LayoutId, ()) {
        let laid = self.sized(window, |child, window| child.request_layout(window, cx));
        (laid, ())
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
        self.sized(window, |child, window| child.prepaint(window, cx));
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
        self.sized(window, |child, window| child.paint(window, cx));
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        AvailableSpace, InteractiveElement, Styled, TestAppContext, div, point, px, rems, size,
    };

    use super::*;

    #[gpui::test]
    fn what_is_in_it_is_as_large_as_it_says(cx: &mut TestAppContext) {
        let cx = cx.add_empty_window();
        for (share, wanted) in [(0.5, 8.0), (1.0, 16.0)] {
            let room = size(AvailableSpace::MinContent, AvailableSpace::MinContent);
            let child = div().size(rems(1.0)).debug_selector(|| "grown".into());
            let growing = Growing::new(child, share);
            cx.draw(point(px(0.0), px(0.0)), room, |_, _| growing);
            let grown = cx.debug_bounds("grown").expect("the child");
            assert_eq!(grown.size.width, px(wanted), "{share}");
        }
    }
}
