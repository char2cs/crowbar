use crate::ide::swipe::gesture::pending_touch::PendingTouch;
use crate::tree::edge::Edge;

#[derive(Debug, Clone, Default)]
pub(super) enum GestureStage {
    #[default]
    Idle,
    Pending(PendingTouch),
    Swiping(Edge),
}
