use std::rc::Rc;
use std::time::Instant;

use sidebar::RowId;
use ui::Motion;

use crate::panels::chats::region::Region;
use crate::panels::chats::shown_cache::ShownRows;

pub(crate) struct Frame {
    pub(crate) shown: Rc<ShownRows>,
    pub(crate) regions: Vec<Region>,
    pub(crate) time: (Instant, Motion),
    pub(crate) width: f32,
    pub(crate) current: Option<RowId>,
}
