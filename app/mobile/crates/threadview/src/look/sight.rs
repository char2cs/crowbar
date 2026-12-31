use gpui::{Bounds, Pixels, Point, SharedString};
use sheet::Frame;
use ui::{PartRole, PartState, ReadPart};

use crate::look::thing::Thing;

#[derive(Debug, Clone)]
pub(crate) struct Sight {
    pub(crate) thing: Thing,
    pub(crate) bounds: Bounds<Pixels>,
    pub(crate) part: ReadPart,
}

impl Sight {
    pub(crate) fn new(
        label: impl Into<SharedString>,
        role: PartRole,
        thing: Thing,
    ) -> Self {
        Self {
            part: ReadPart::new(thing.id(), label, role),
            thing,
            bounds: Bounds::default(),
        }
    }

    pub(crate) fn button(
        label: impl Into<SharedString>,
        thing: Thing,
    ) -> Self {
        Self::new(label, PartRole::Button, thing)
    }

    pub(crate) fn valued(
        self,
        value: Option<String>,
    ) -> Self {
        let part = self.part.valued(value);
        Self { part, ..self }
    }

    pub(crate) fn in_state(
        self,
        state: Option<PartState>,
    ) -> Self {
        let part = self.part.in_state(state);
        Self { part, ..self }
    }

    pub(super) fn is_told(&self) -> bool {
        self.thing != Thing::Lot
    }

    pub(super) fn is_under(
        &self,
        at: Point<Pixels>,
    ) -> bool {
        self.part.frame.contains(&at)
    }

    pub(super) fn at(
        self,
        bounds: Bounds<Pixels>,
        visible: Bounds<Pixels>,
    ) -> Self {
        Self {
            thing: self.thing,
            part: self.part.at(visible),
            bounds,
        }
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
    use gpui::{point, px, size};

    use super::*;

    #[test]
    fn a_sight_tells_the_part_of_it_that_is_on_the_screen() {
        let whole = Bounds::new(point(px(8.0), px(-10.0)), size(px(300.0), px(50.0)));
        let shown = Bounds::new(point(px(8.0), px(0.0)), size(px(300.0), px(40.0)));
        let sight = Sight::button("Sync", Thing::Back)
            .valued(Some("Working".to_owned()))
            .in_state(Some(PartState::Selected))
            .at(whole, shown);
        assert_eq!(sight.bounds, whole);
        assert_eq!(frame_of(sight.part.frame), frame_of(shown));
        assert_eq!(sight.part.value.as_deref(), Some("Working"));
        assert_eq!(sight.part.states, [PartState::Selected]);
        assert!(sight.is_told() && sight.is_under(point(px(20.0), px(5.0))));
        assert!(!sight.is_under(point(px(20.0), px(-5.0))));
    }
}
