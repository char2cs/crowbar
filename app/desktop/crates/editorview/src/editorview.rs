use gpui::{App, KeyBinding};

use crate::look::theme::follow_shell;
use crate::view::keys::save_key::{CHORD, CONTEXT, Save};

pub fn init(cx: &mut App) {
    gpui_kit::component::init(cx);
    follow_shell(cx);
    cx.bind_keys([KeyBinding::new(CHORD, Save, Some(CONTEXT))]);
    cx.bind_keys(crate::view::keys::bindings());
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn init_installs_the_editor_theme(cx: &mut TestAppContext) {
        cx.update(|cx| {
            init(cx);
            assert!(cx.has_global::<gpui_kit::component::Theme>());
        });
    }
}
