use gpui::ElementId;

use crate::display::floating::portal::cover::Away;
use crate::display::floating::portal::float::Float;

pub(crate) struct Opening(
    pub(crate) ElementId,
    pub(crate) Float,
    pub(crate) Option<Away>,
);
