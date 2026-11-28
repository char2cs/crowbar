use gpui::SharedString;
use sidebar::Row;
use ui::Palette;

use crate::sidebar::RowHandler;

pub(crate) struct ClusterSpec<'a> {
    pub(crate) row: &'a Row,
    pub(crate) group: SharedString,
    pub(crate) unfolded: f32,
    pub(crate) palette: &'a Palette,
    pub(crate) handler: RowHandler,
}
