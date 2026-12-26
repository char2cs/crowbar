use gpui::{Entity, Subscription};

use crate::shell::shell_view::panel::navigation::spaces::theme::theme_editor::ThemeEditor;

pub(super) struct FirstRunStage {
    pub(super) view: Entity<oobe::View>,
    pub(super) editor: ThemeEditor,
    pub(super) _events: [Subscription; 2],
}
