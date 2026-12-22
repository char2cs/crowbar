mod error;
mod pane_host;
pub(crate) mod scheme;
mod slot;
#[cfg(test)]
mod test_support;

pub use error::{Error, Result};
pub use pane_host::catalog::{
    BundleAsset, BundleSource, DirBundle, EXTENSION_PARAM, ExtensionBundles, ExtensionView,
    ExtensionViews, Found, IdeTab, IdeTabs, Installs, Multiplicity, Offer, PaneBundles, PaneKind,
    PaneLifecycle, PaneRegistry, PaneType, Surface, UiDigests, VIEW_PARAM, ViewScope,
};
pub use pane_host::{
    BrowseAction, Covered, FrozenPage, Keyboard, LayoutSnapshot, ModalPage, Overlays, PageNotice,
    PaneDisplay, PaneHost, PaneKinds, SidebarPanel, SyncReport, Ticket, VisiblePane,
};
pub use protocol::PaneOrigin;
pub use scheme::{Assignment, MenuAsk, OriginTable, PaneMenus, PaneProtocol, PaneTables};
pub use slot::{Config, HostEvent, Inbound, IpcMessage};
