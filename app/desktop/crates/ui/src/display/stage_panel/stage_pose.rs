/// Where one header child of a [`StagePanel`](crate::StagePanel) is drawn.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct StagePose {
    /// How far right of its place it sits, in pixels.
    pub offset_x: f32,
    /// How opaque it is.
    pub alpha: f32,
}

impl StagePose {
    /// In its place and opaque.
    pub const REST: Self = Self {
        offset_x: 0.0,
        alpha: 1.0,
    };
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{TestAppContext, px};

    use super::*;
    use crate::display::stage_panel::StagePanel;
    use crate::test_support::probe::open;

    fn posed(offset_x: f32) -> StagePanel {
        let pose = StagePose {
            offset_x,
            ..StagePose::REST
        };
        StagePanel::new("Title")
            .header_poses(move |_| pose)
            .body_alpha(pose.alpha)
    }

    #[gpui::test]
    fn a_pose_shifts_the_header_sideways_without_moving_the_panel(cx: &mut TestAppContext) {
        let shift = Rc::new(Cell::new(0.0_f32));
        let held = Rc::clone(&shift);
        let cx = open(cx, move |_, _| posed(held.get()));
        let title = cx.debug_bounds("stage-title").expect("the title");
        let panel = cx.debug_bounds("stage-panel").expect("the panel");
        shift.set(30.0);
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        let shifted = cx.debug_bounds("stage-title").expect("the title");
        assert_eq!(shifted.left() - title.left(), px(30.0));
        assert_eq!(cx.debug_bounds("stage-panel"), Some(panel));
    }
}
