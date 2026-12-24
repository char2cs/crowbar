mod catalog;
mod error;
mod pane_host;
pub(crate) mod scheme;
#[cfg(test)]
mod test_support;

pub use catalog::{
    BundleAsset, BundleSource, EXTENSION_PARAM, ExtensionBundles, ExtensionView, ExtensionViews,
    Found, IdeTab, IdeTabs, Installs, Multiplicity, Offer, PaneBundles, PaneKind, PaneLifecycle,
    PaneRegistry, PaneType, Surface, UiDigests, VIEW_PARAM, ViewScope,
};
pub use error::{Error, Result};
pub use pane_host::slot::{Config, HostEvent, Inbound, IpcMessage};
pub use pane_host::{
    BrowseAction, Covered, ExtensionEvent, FrozenPage, Keyboard, LayoutSnapshot, ModalPage,
    Overlays, PageGrounds, PageNotice, PaneDisplay, PaneHost, PaneKinds, SidebarPanel, SyncReport,
    Ticket, VisiblePane,
};
pub use protocol::PaneOrigin;
pub use scheme::{
    Assignment, DirBundle, MenuAsk, OriginTable, PaneMenus, PaneProtocol, PaneTables,
};
