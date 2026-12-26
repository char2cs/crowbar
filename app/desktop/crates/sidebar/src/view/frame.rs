mod display;
mod placement;
mod preferences;

pub use display::ExtensionPanel;
pub use display::Mode;
pub use display::Panel;
pub use display::Presentation;
pub use display::Scope;
pub use display::Visibility;
pub use placement::DockSide;
pub use placement::PeekZone;
pub(crate) use placement::REMOVAL_DRAIN_SECONDS;
pub use placement::{KeyStep, ResizeDrag, ResizeKey, Resizing};
pub use preferences::Preferences;
