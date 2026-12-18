use gpui::SharedString;

use crate::tabbar::action::tab_action::TabAction;
use crate::tabbar::tab::tab_state::TabState;

pub struct OverflowEntry {
    pub label: SharedString,
    pub state: TabState,
    pub select: TabAction,
}

ui::opaque_debug!(OverflowEntry);
