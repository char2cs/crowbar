mod action_bar;
mod color_action;
mod dot_travel;
mod field_gesture;
mod field_ground;
mod field_pointer;
mod field_view;
mod scheme_bar;

use std::sync::Arc;
use std::time::Instant;

use gpui::{Pixels, Point, RenderImage};
use gradient::ColorDot;
use ui::Motion;

use dot_travel::DotTravel;
use field_gesture::FieldGesture;
use field_ground::FieldGround;

#[derive(Debug)]
pub(crate) struct DotField {
    gesture: FieldGesture,
    travel: DotTravel,
    ground: FieldGround,
    origin: Point<Pixels>,
}

impl DotField {
    pub(crate) fn resting(dots: &[ColorDot]) -> Self {
        Self {
            gesture: FieldGesture::default(),
            travel: DotTravel::resting(dots),
            ground: FieldGround::default(),
            origin: Point::default(),
        }
    }

    pub(crate) fn is_held(&self) -> bool {
        self.gesture == FieldGesture::Dragging
    }

    pub(crate) fn follow(
        &mut self,
        dots: &[ColorDot],
        clock: (Instant, Motion),
    ) {
        match self.gesture {
            FieldGesture::Dragging => self.travel.pin(dots),
            FieldGesture::Idle | FieldGesture::Pressed => self.travel.follow(dots, clock),
        }
    }

    pub(crate) fn is_running(
        &self,
        clock: (Instant, Motion),
    ) -> bool {
        self.travel.is_running(clock)
    }

    pub(crate) fn drawn(&self) -> Option<Arc<RenderImage>> {
        self.ground.drawn()
    }

    fn spot(
        &self,
        at: Point<Pixels>,
    ) -> gradient::Point {
        let local = at - self.origin;
        gradient::Point::new(f64::from(local.x), f64::from(local.y))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px};

    use super::*;

    #[test]
    fn a_window_position_is_read_in_the_field_s_units() {
        let mut field = DotField::resting(&[]);
        field.origin = point(px(11.0), px(11.0));
        let spot = field.spot(point(px(311.0), px(182.0)));
        assert_eq!(spot, gradient::Point::new(300.0, 171.0), "{spot:?}");
    }
}
