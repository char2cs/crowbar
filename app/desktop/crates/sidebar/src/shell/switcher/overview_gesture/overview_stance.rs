use crate::frame::DockSide;

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum OverviewStance {
    AtTop(DockSide),
    Scrolled,
    Open(DockSide),
    AtEnd(DockSide),
    Opening { side: DockSide, progress: f32 },
    Closing { side: DockSide, progress: f32 },
}
