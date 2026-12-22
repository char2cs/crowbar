mod bundle;
pub(crate) mod install;
mod registry;
mod view_scope;

pub(crate) use bundle::mime_for;
pub use bundle::{BundleAsset, BundleSource, ExtensionBundles, Found, PaneBundles, UiDigests};
pub use install::installs::Installs;
pub use install::offer::Offer;
pub use registry::extension_view::{EXTENSION_PARAM, ExtensionView, VIEW_PARAM};
pub use registry::extension_views::ExtensionViews;
pub use registry::ide_tab::IdeTab;
pub use registry::ide_tabs::IdeTabs;
pub use registry::pane_registry::PaneRegistry;
pub use registry::pane_type::{Multiplicity, PaneKind, PaneLifecycle, PaneType, Surface};
pub use view_scope::ViewScope;
