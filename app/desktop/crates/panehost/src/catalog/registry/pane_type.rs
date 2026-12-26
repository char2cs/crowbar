mod multiplicity;
mod pane_kind;
mod pane_lifecycle;
mod surface;

pub use multiplicity::Multiplicity;
pub use pane_kind::PaneKind;
pub use pane_lifecycle::PaneLifecycle;
pub use surface::Surface;

use protocol::PaneTypeId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PaneType {
    pub id: PaneTypeId,
    pub title: String,
    pub entry: String,
    pub kind: PaneKind,
    pub lifecycle: PaneLifecycle,
    pub multiplicity: Multiplicity,
    pub surface: Option<Surface>,
}
