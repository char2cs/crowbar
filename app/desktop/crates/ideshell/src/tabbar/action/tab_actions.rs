use std::rc::Rc;

use gpui::{App, Window};
use protocol::PaneId;
use ui::MenuItem;

use crate::tabbar::action::tab_action::TabAction;
use crate::tabbar::strip::overflow_entry::OverflowEntry;

pub type StripKeys = Rc<dyn Fn(&str, &mut Window, &mut App)>;
pub type TabMenu = Rc<dyn Fn(&App) -> Rc<[MenuItem]>>;
pub type TabOverflow = Rc<dyn Fn(&App) -> Vec<OverflowEntry>>;
pub type TabMove = Rc<dyn Fn(&PaneId, usize, &mut Window, &mut App)>;

pub struct TabActions {
    pub select: TabAction,
    pub close: TabAction,
    pub remove: TabAction,
    pub keep: Option<TabAction>,
}

ui::opaque_debug!(TabActions);
