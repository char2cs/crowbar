use layout::SidebarSide;

use crate::geometry::chrome::sidebar_edge::SidebarEdge;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub struct ChromeContext {
    pub sidebar: SidebarEdge,
    pub side: SidebarSide,
}
