mod catalog;
mod error;
mod pane_host;
mod panehost;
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
    BrowseAction, Covered, ExtensionEvent, FrozenPage, Ground, Keyboard, LayoutSnapshot, ModalPage,
    Overlays, PageNotice, PaneDisplay, PaneHost, PaneKinds, PaneWindow, SidebarPanel, SyncReport,
    Ticket, VisiblePane, WindowLook,
};
pub use panehost::core::core_panes::{
    PICTURE_IN_PICTURE, PLACEMENT, chat_params, chat_type, folder_type, register_core_panes,
};
pub use panehost::core::serials::Serials;
#[cfg(feature = "fake")]
pub use panehost::fake::{FOLLOWS, PRESSED, host_chat, terminal_layout};
pub use panehost::find::focused_chat::{chat_of_pane, chat_of_tab, chat_pane, focused_chat};
pub use panehost::find::open_chats::{
    chat_panes, composers_showing, open_chats, panes_showing, tab_chats,
};
pub use panehost::find::tab_context::{TabContext, context_of, host_pane, tab_context};
pub use panehost::find::terminal_root::terminal_root;
pub use panehost::find::view_params::{folder_view, marks_view, owner_of, thread_view};
pub use panehost::marks::dirty_panes::DirtyPanes;
pub use panehost::marks::titles::Titles;
pub use panehost::open::file_target::FileTarget;
pub use panehost::open::pane_opener::{
    extension_tab_commands, focus_commands, held_tab, move_to_new_tab, open_at, open_view_commands,
    promote_composer,
};
pub use panehost::open::pane_spec::PaneSpec;
pub use panehost::open::terminal_state::{
    TERMINAL_NAME, TERMINAL_SESSION, opened_state, terminal_label, terminals_in, with_session,
    without_session,
};
pub use panehost::tab_cap::{evictions, limit};
pub use protocol::PaneOrigin;
pub use scheme::{
    Assignment, DirBundle, MenuAsk, OriginTable, PaneMenus, PaneProtocol, PaneTables,
};
