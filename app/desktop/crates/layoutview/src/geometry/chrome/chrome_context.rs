use layout::SidebarSide;
use protocol::WindowHeader;

use crate::geometry::chrome::sidebar_edge::SidebarEdge;

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct ChromeContext {
    pub sidebar: SidebarEdge,
    pub side: SidebarSide,
    pub corner: Option<WindowHeader>,
}
