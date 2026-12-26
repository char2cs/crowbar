mod dock_side;
mod metrics;
mod peek_zone;
mod separator;

pub use dock_side::DockSide;
pub(crate) use metrics::REMOVAL_DRAIN_SECONDS;
pub(super) use metrics::{
    COLLAPSE_BELOW, DEFAULT_WIDTH, KEY_STEP, KEY_STEP_LARGE, MAX_WIDTH, MIN_WIDTH, NARROW_BELOW,
    PEEK_TRIGGER, WINDOW_SHARE,
};
pub use peek_zone::PeekZone;
pub use separator::{KeyStep, ResizeDrag, ResizeKey, Resizing};
