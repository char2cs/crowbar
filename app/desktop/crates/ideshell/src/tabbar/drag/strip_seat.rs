use gpui::{Entity, Pixels};
use protocol::PaneId;

use crate::tabbar::strip::strip_state::StripState;

#[derive(Clone)]
pub(crate) struct StripSeat {
    pub(crate) pane: PaneId,
    pub(crate) index: usize,
    pub(crate) tabs: usize,
    pub(crate) slide: Option<(usize, Pixels)>,
    pub(crate) strip: Entity<StripState>,
}
