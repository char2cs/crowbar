use gpui::{Bounds, Pixels, Point, point, px, size};
use sheet::{Element, ElementRole, ElementState, Frame};

use crate::look::thing::Thing;

#[derive(Debug, Clone)]
pub(crate) struct Sight {
    pub(crate) thing: Thing,
    pub(crate) bounds: Bounds<Pixels>,
    pub(crate) element: Element,
}

impl Sight {
    pub(crate) fn new(
        label: impl Into<String>,
        role: ElementRole,
        thing: Thing,
    ) -> Self {
        let element = Element {
            id: thing.id(),
            frame: frame_of(Bounds::default()),
            label: label.into(),
            role,
            value: None,
            states: Vec::new(),
        };
        Self {
            thing,
            bounds: Bounds::default(),
            element,
        }
    }

    pub(crate) fn button(
        label: impl Into<String>,
        thing: Thing,
    ) -> Self {
        Self::new(label, ElementRole::Button, thing)
    }

    pub(crate) fn valued(
        mut self,
        value: Option<String>,
    ) -> Self {
        self.element.value = value;
        self
    }

    pub(crate) fn in_state(
        mut self,
        state: Option<ElementState>,
    ) -> Self {
        self.element.states.extend(state);
        self
    }

    pub(super) fn is_seen(&self) -> bool {
        self.element.frame.width > 0.0 && self.element.frame.height > 0.0
    }

    pub(super) fn is_under(
        &self,
        at: Point<Pixels>,
    ) -> bool {
        let Frame {
            x,
            y,
            width,
            height,
        } = self.element.frame;
        let visible = Bounds::new(point(px(x), px(y)), size(px(width), px(height)));
        visible.contains(&at)
    }

    pub(super) fn at(
        mut self,
        bounds: Bounds<Pixels>,
        visible: Bounds<Pixels>,
    ) -> Self {
        self.bounds = bounds;
        self.element.frame = frame_of(visible);
        self
    }
}

pub(crate) fn frame_of(bounds: Bounds<Pixels>) -> Frame {
    Frame {
        x: bounds.origin.x.into(),
        y: bounds.origin.y.into(),
        width: bounds.size.width.into(),
        height: bounds.size.height.into(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_sight_tells_the_part_of_it_that_is_on_the_screen() {
        let whole = Bounds::new(point(px(8.0), px(-10.0)), size(px(300.0), px(50.0)));
        let shown = Bounds::new(point(px(8.0), px(0.0)), size(px(300.0), px(40.0)));
        let sight = Sight::button("Sync", Thing::Back)
            .valued(Some("Working".to_owned()))
            .in_state(Some(ElementState::Selected))
            .at(whole, shown);
        assert_eq!(sight.bounds, whole);
        assert_eq!(sight.element.frame, frame_of(shown));
        assert_eq!(sight.element.value.as_deref(), Some("Working"));
        assert_eq!(sight.element.states, [ElementState::Selected]);
        assert!(sight.is_seen() && sight.is_under(point(px(20.0), px(5.0))));
        assert!(!sight.is_under(point(px(20.0), px(-5.0))));
    }
}
