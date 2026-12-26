use gpui::{Pixels, px};
use ui::text_size;

pub(crate) const FOLDER_LABEL: &str = "Folder";
pub(crate) const FOLDER_PLACEHOLDER: &str = "/absolute/path";
pub(crate) const NAME_LABEL: &str = "Name";
pub(crate) const NAME_NOTE: &str = "(optional)";
pub(crate) const NAME_PLACEHOLDER: &str = "Derived from folder name";
pub(crate) const ADDING: &str = "Adding…";
pub(crate) const CANCEL: &str = "Cancel";
pub(crate) const BODY_X: Pixels = px(24.0);
pub(crate) const BODY_Y: Pixels = px(20.0);
pub(crate) const SECTION_GAP: Pixels = px(20.0);
pub(crate) const LABEL_GAP: Pixels = px(8.0);
pub(crate) const ROW_GAP: Pixels = px(8.0);
pub(crate) const LABEL: gpui::Rems = text_size::of(14.0);
pub(crate) const NOTE: gpui::Rems = text_size::of(12.0);
