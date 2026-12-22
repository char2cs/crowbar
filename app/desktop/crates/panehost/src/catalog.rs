mod bundle;
pub(crate) mod install;
mod registry;
mod view_scope;

pub use bundle::{
    BundleAsset, BundleSource, DirBundle, ExtensionBundles, Found, PaneBundles, UiDigests,
};
pub use install::installs::Installs;
pub use install::offer::Offer;
pub use registry::extension_views::{EXTENSION_PARAM, ExtensionView, ExtensionViews, VIEW_PARAM};
pub use registry::ide_tabs::{IdeTab, IdeTabs};
pub use registry::pane_registry::PaneRegistry;
pub use registry::pane_type::{Multiplicity, PaneKind, PaneLifecycle, PaneType, Surface};
pub use view_scope::ViewScope;
