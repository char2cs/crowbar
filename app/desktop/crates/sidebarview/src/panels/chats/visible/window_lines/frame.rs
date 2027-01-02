use std::rc::Rc;
use std::time::Instant;

use sidebar::RowId;
use ui::Motion;

use crate::panels::chats::tree::Moves;
use crate::panels::chats::visible::ShownRows;
use crate::panels::chats::visible::region::Region;

pub(crate) struct Frame {
    pub(crate) shown: Rc<ShownRows>,
    pub(crate) regions: Vec<Region>,
    pub(in crate::panels::chats) moves: Moves,
    pub(crate) time: (Instant, Motion),
    pub(crate) width: f32,
    pub(crate) current: Option<RowId>,
}
