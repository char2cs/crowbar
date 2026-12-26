use gpui::{Entity, FocusHandle, WeakEntity};
use layout::TabId;
use layoutview::LayoutView;
use sidebarview::Sidebar;

use crate::panes::strip::frozen::frozen_layer::FrozenLayer;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::space::stage::Stage;
use crate::shell::window::frame::backdrop::Backdrop;

pub(crate) struct PipParts {
    pub(crate) shell: WeakEntity<ShellView>,
    pub(crate) tab: TabId,
    pub(crate) layout: Entity<LayoutView>,
    pub(crate) frozen: Entity<FrozenLayer>,
    pub(crate) stage: Entity<Stage>,
    pub(crate) sidebar: Entity<Sidebar>,
    pub(crate) backdrop: Entity<Backdrop>,
    pub(crate) focus: FocusHandle,
}
