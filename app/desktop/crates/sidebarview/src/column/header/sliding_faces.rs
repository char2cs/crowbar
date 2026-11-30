use gpui::{
    AnyElement, App, AvailableSpace, Bounds, Element, ElementId, GlobalElementId,
    InspectorElementId, LayoutId, Pixels, Size, Style, Window, point, size,
};

pub(super) struct SlidingFaces {
    faces: Vec<(AnyElement, f32)>,
    height: Pixels,
}

impl SlidingFaces {
    pub(super) fn new(
        faces: Vec<(AnyElement, f32)>,
        height: Pixels,
    ) -> Self {
        Self { faces, height }
    }

    fn width(
        &mut self,
        window: &mut Window,
        cx: &mut App,
    ) -> Pixels {
        let natural = size(
            AvailableSpace::MaxContent,
            AvailableSpace::Definite(self.height),
        );
        let progress = self.faces.first().map_or(0.0, |(_, share)| share.abs());
        let widths: Vec<Pixels> = self
            .faces
            .iter_mut()
            .map(|(face, _)| face.layout_as_root(natural, window, cx).width)
            .collect();
        let from = widths.first().copied().unwrap_or_default();
        let to = widths.last().copied().unwrap_or_default();
        from + (to - from) * progress
    }
}

impl Element for SlidingFaces {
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
        let wanted = Size {
            width: self.width(window, cx).into(),
            height: self.height.into(),
        };
        let style = Style {
            size: wanted,
            min_size: size(gpui::px(0.0).into(), self.height.into()),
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
        let slot = bounds.size.map(AvailableSpace::Definite);
        for (face, share) in &mut self.faces {
            let shift = point(bounds.size.width * *share, Pixels::ZERO);
            face.layout_as_root(slot, window, cx);
            face.prepaint_at(bounds.origin + shift, window, cx);
        }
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
        for (face, _) in &mut self.faces {
            face.paint(window, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        InteractiveElement as _, IntoElement as _, ParentElement as _, Styled as _, TestAppContext,
        div, px,
    };

    use super::*;

    const HEIGHT: f32 = 10.0;
    const CASES: [(f32, f32, f32); 3] = [(0.0, 20.0, 20.0), (0.5, 40.0, 20.0), (1.0, 60.0, 0.0)];

    fn face(
        selector: &'static str,
        natural: f32,
    ) -> AnyElement {
        let content = div().w(px(natural)).h(px(HEIGHT));
        let face = div().debug_selector(move || selector.into()).w_full();
        face.child(content).into_any_element()
    }

    fn slid(progress: f32) -> SlidingFaces {
        let leaving = (face("leaving", 20.0), -progress);
        let arriving = (face("arriving", 60.0), 1.0 - progress);
        SlidingFaces::new(vec![leaving, arriving], px(HEIGHT))
    }

    #[gpui::test]
    fn the_slot_is_between_its_faces_widths_by_how_far_they_slid(cx: &mut TestAppContext) {
        let cx = cx.add_empty_window();
        for (progress, width, left) in CASES {
            let room = size(px(500.0), px(100.0));
            cx.draw(point(px(0.0), px(0.0)), room, |_, _| slid(progress));
            let arriving = cx.debug_bounds("arriving").expect("drawn");
            let seen = (arriving.size.width, arriving.origin.x);
            assert_eq!(seen, (px(width), px(left)), "{progress}");
        }
    }
}
