use crate::pane_host::catalog::{ExtensionViews, IdeTabs, Installs};
use crate::scheme::dropped::dropped_files::DroppedFiles;
use crate::scheme::guard::origin_table::OriginTable;
use crate::scheme::menu::pane_menus::PaneMenus;

#[derive(Debug, Clone, Default)]
pub struct PaneTables {
    pub origins: OriginTable,
    pub menus: PaneMenus,
    pub installs: Installs,
    pub ide_tabs: IdeTabs,
    pub views: ExtensionViews,
    pub(crate) dropped: DroppedFiles,
}
