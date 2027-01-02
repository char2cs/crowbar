use std::ops::Range;

use gpui::{
    AnyElement, App, AvailableSpace, Bounds, ContentMask, Element, ElementId, GlobalElementId,
    InspectorElementId, InteractiveElement, IntoElement, LayoutId, ParentElement, Pixels, Size,
    Style, Styled, Window, div,
};

use crate::view::draw::fade::Fade;
use crate::view::draw::fade::strip::Strip;

type Picture = Box<dyn Fn(Range<f32>) -> AnyElement>;
type Masked = (Bounds<Pixels>, AnyElement);

pub(crate) struct Faded {
    whole: AnyElement,
    fades: &'static [Fade],
    picture: Picture,
}

impl Faded {
    pub(crate) fn new(
        whole: impl IntoElement,
        fades: &'static [Fade],
        picture: impl Fn(Range<f32>) -> AnyElement + 'static,
    ) -> Self {
        Self {
            whole: whole.into_any_element(),
            fades,
            picture: Box::new(picture),
        }
    }

    fn copied(
        &self,
        nth: usize,
        strip: &Strip,
    ) -> AnyElement {
        div()
            .id(("fade", nth))
            .relative()
            .size_full()
            .opacity(strip.share)
            .child((self.picture)(strip.along.clone()))
            .into_any_element()
    }
}

impl Element for Faded {
    type RequestLayoutState = ();
    type PrepaintState = Vec<Masked>;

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
        let whole = self.whole.request_layout(window, cx);
        let size = Size::full();
        let style = Style {
            size,
            ..Style::default()
        };
        (window.request_layout(style, [whole], cx), ())
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        (): &mut (),
        window: &mut Window,
        cx: &mut App,
    ) -> Vec<Masked> {
        self.whole.prepaint(window, cx);
        let strips = self
            .fades
            .iter()
            .flat_map(|fade| fade.strips(bounds, window));
        let strips: Vec<Strip> = strips.collect();
        let pictures = strips.iter().enumerate().map(|(nth, strip)| {
            let mut picture = self.copied(nth, strip);
            let untouchable = masked(Bounds::new(strip.frame.origin, Size::default()));
            let place = |window: &mut Window| lay(&mut picture, bounds, window, cx);
            window.with_content_mask(Some(untouchable), place);
            (strip.frame, picture)
        });
        pictures.collect()
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        (): &mut (),
        pictures: &mut Vec<Masked>,
        window: &mut Window,
        cx: &mut App,
    ) {
        let all = window.content_mask().bounds;
        let solids = self.fades.iter().map(|fade| fade.solid(bounds, window));
        let solid = solids.fold(all, |held, one| held.intersect(&one));
        window.with_content_mask(Some(masked(solid)), |window| {
            self.whole.paint(window, cx);
        });
        for (frame, picture) in pictures {
            let mask = masked(*frame);
            window.with_content_mask(Some(mask), |window| picture.paint(window, cx));
        }
    }
}

fn lay(
    picture: &mut AnyElement,
    bounds: Bounds<Pixels>,
    window: &mut Window,
    cx: &mut App,
) {
    let room = bounds.size.map(AvailableSpace::Definite);
    picture.prepaint_as_root(bounds.origin, room, window, cx);
}

fn masked(bounds: Bounds<Pixels>) -> ContentMask<Pixels> {
    ContentMask { bounds }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{TestAppContext, point, px, size};

    use super::*;
    use crate::view::draw::fade::LIST;

    #[gpui::test]
    fn only_what_lies_in_the_edge_is_drawn_again(cx: &mut TestAppContext) {
        let asked = Rc::new(RefCell::new(Vec::new()));
        let held = Rc::clone(&asked);
        let cx = cx.add_empty_window();
        let room = size(px(100.0), px(100.0));
        let picture = move |along| {
            held.borrow_mut().push(along);
            div().into_any_element()
        };
        cx.draw(point(px(0.0), px(0.0)), room, move |_, _| {
            Faded::new(div().size_full(), LIST, picture)
        });
        let mut asked = asked.take();
        asked.sort_by(|one, next| one.start.total_cmp(&next.start));
        let ends = asked.first().zip(asked.last());
        let ends = ends.map(|(first, last)| (first.start, last.end));
        assert_eq!(ends, Some((74.0, 100.0)));
        let mut pairs = asked.iter().zip(asked.iter().skip(1));
        assert!(pairs.all(|(one, next)| one.end <= next.start), "{asked:?}");
    }
}
