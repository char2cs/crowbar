use themepicker::PickerMemory;
use ui::Theme;

use crate::shell::shell_view::spaces::theme_source::ThemeSource;

#[derive(Default)]
pub(crate) struct ThemeMemory {
    pub(crate) applied: Option<(ThemeSource, Theme)>,
    pub(crate) picker: PickerMemory,
}
