use terminal::Snapshot;

use crate::terminal_view::paint::layout::view_layout::ViewLayout;
use crate::terminal_view::paint::shaping::Shaping;

pub(crate) struct Frame {
    pub(crate) snapshot: Snapshot,
    pub(crate) layout: ViewLayout,
    pub(crate) shaping: Shaping,
}
