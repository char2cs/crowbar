use crate::ide::swipe::gesture::step::pending_touch::PendingTouch;
use crate::layout::tree::edge::Edge;

#[derive(Debug, Clone, Default)]
pub(crate) enum GestureStage {
    #[default]
    Idle,
    Pending(PendingTouch),
    Swiping(Edge),
}
