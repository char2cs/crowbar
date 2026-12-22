use crate::session::switcher::swipe::slide_direction::SlideDirection;

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum SwipeStep {
    Pass,
    Swallow,
    Track {
        direction: SlideDirection,
        progress: f32,
    },
    Commit {
        direction: SlideDirection,
        progress: f32,
    },
    Revert {
        progress: f32,
    },
}
