use std::rc::Rc;
use std::sync::Arc;
use std::sync::atomic::AtomicBool;

use gpui::{Entity, Subscription};
use layoutview::LayoutView;
use sidebarview::Sidebar;
use store::SettingsAdapter;
use ui::ToastQueue;
use viewtabs::TabBar;

use crate::panes::surface::content::source::shell_pane_source::ShellPaneSource;
use crate::shell::shell_view::compose::assembly::space::stage::Stage;
use crate::shell::shell_view::compose::assembly::space::workspace::Workspace;
use crate::shell::shell_view::compose::assembly::wiring::pane_area::PaneArea;
use crate::shell::window::frame::backdrop::Backdrop;

pub(crate) struct Built {
    pub(crate) data: Rc<store::Store>,
    pub(crate) data_queued: Arc<AtomicBool>,
    pub(crate) settings_backend: Option<SettingsAdapter>,
    pub(crate) layout: Entity<LayoutView>,
    pub(crate) backdrop: Entity<Backdrop>,
    pub(crate) tabs: Entity<TabBar>,
    pub(crate) workspace: Entity<Workspace>,
    pub(crate) stage: Entity<Stage>,
    pub(crate) source: Rc<ShellPaneSource>,
    pub(crate) sidebar: Entity<Sidebar>,
    pub(crate) startup: Entity<startup::View>,
    pub(crate) notices: Entity<ToastQueue>,
    pub(crate) pane_area: PaneArea,
    pub(crate) subscriptions: Vec<Subscription>,
}
