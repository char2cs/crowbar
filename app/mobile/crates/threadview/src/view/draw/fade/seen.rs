use gpui::ScrollHandle;
use ui::Extents;

use crate::view::draw::rowset::Rowset;

pub(crate) struct Seen {
    pub(crate) extents: Extents,
    pub(crate) scroll: ScrollHandle,
    pub(crate) rows: Rowset,
}
