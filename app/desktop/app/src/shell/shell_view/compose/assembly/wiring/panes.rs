use std::rc::Rc;

use gpui::Entity;
use layoutview::LayoutView;
use viewtabs::TabBar;

use crate::panes::strip::frozen::frozen_layer::FrozenLayer;
use crate::panes::surface::content::source::shell_pane_source::ShellPaneSource;
use crate::shell::shell_view::compose::assembly::space::stage::Stage;
use crate::shell::shell_view::compose::assembly::space::workspace::Workspace;

pub(crate) struct Panes {
    pub(crate) layout: Entity<LayoutView>,
    pub(crate) frozen: Entity<FrozenLayer>,
    pub(crate) tabs: Entity<TabBar>,
    pub(crate) stage: Entity<Stage>,
    pub(crate) workspace: Entity<Workspace>,
    pub(crate) source: Rc<ShellPaneSource>,
}
