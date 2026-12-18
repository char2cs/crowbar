use gpui::{Entity, Subscription};

use crate::shell::shell_view::panel::navigation::spaces::theme::theme_editor::ThemeEditor;

pub(crate) struct FirstRunStage {
    pub(crate) view: Entity<oobe::View>,
    pub(crate) editor: ThemeEditor,
    pub(crate) _events: [Subscription; 2],
}
