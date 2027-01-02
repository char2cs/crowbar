use gpui::{
    AnyElement, App, AvailableSpace, Bounds, ContentMask, Element, ElementId, GlobalElementId,
    InspectorElementId, LayoutId, Pixels, Size, Style, Window,
};

pub(super) struct Portion {
    pub(super) share: f32,
    pub(super) whole: AnyElement,
}

impl Element for Portion {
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
        let room = Size::new(AvailableSpace::MaxContent, AvailableSpace::MaxContent);
        let whole = self.whole.layout_as_root(room, window, cx);
        let style = Style {
            flex_basis: (whole.width * self.share).into(),
            flex_grow: self.share,
            flex_shrink: 0.0,
            ..Style::default()
        };
        (window.request_layout(style, [], cx), ())
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        (): &mut (),
        window: &mut Window,
        cx: &mut App,
    ) {
        window.with_content_mask(Some(between_the_sides(bounds, window)), |window| {
            self.whole
                .prepaint_as_root(bounds.origin, bounds.size.into(), window, cx);
        });
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        (): &mut (),
        (): &mut (),
        window: &mut Window,
        cx: &mut App,
    ) {
        window.with_content_mask(Some(between_the_sides(bounds, window)), |window| {
            self.whole.paint(window, cx);
        });
    }
}

fn between_the_sides(
    mut bounds: Bounds<Pixels>,
    window: &Window,
) -> ContentMask<Pixels> {
    let around = window.content_mask().bounds;
    bounds.origin.y = around.origin.y;
    bounds.size.height = around.size.height;
    ContentMask { bounds }
}

#[cfg(test)]
mod tests {
    use gpui::{
        InteractiveElement as _, IntoElement as _, ParentElement as _, Styled as _, TestAppContext,
        div, point, px, size,
    };

    use super::*;

    fn beside_another(
        share: f32,
        cx: &mut TestAppContext,
    ) -> Pixels {
        let cx = cx.add_empty_window();
        let room = size(px(300.0), px(40.0)).map(AvailableSpace::Definite);
        cx.draw(point(px(0.0), px(0.0)), room, |_, _| {
            let whole = div().w_full().child(div().w(px(100.0)).h(px(40.0)));
            let whole = whole.debug_selector(|| "whole".to_owned());
            let whole = whole.into_any_element();
            let beside = div().w(px(0.0)).flex_grow(1.0).flex_shrink_0();
            let row = div().flex().size_full();
            row.child(Portion { share, whole }).child(beside)
        });
        cx.debug_bounds("whole").unwrap().size.width
    }

    #[gpui::test]
    fn it_takes_its_share_of_its_own_width_and_of_what_is_left(cx: &mut TestAppContext) {
        for (share, width) in [(0.0, 0.0), (0.5, 133.5), (1.0, 200.0)] {
            assert_eq!(beside_another(share, cx), px(width), "{share}");
        }
    }
}
