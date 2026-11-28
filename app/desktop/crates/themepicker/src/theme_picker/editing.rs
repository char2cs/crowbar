use gpui::Context;
use gradient::SpaceTheme;

use crate::picker_event::PickerEvent;
use crate::theme_picker::{ThemePicker, clock};

impl ThemePicker {
    /// The theme a held gesture shows and no [`PickerEvent::Changed`] has carried yet.
    pub fn unsaved(&self) -> Option<&SpaceTheme> {
        self.unsaved.then_some(&self.theme)
    }

    pub(crate) fn edit(
        &mut self,
        change: impl FnOnce(&mut SpaceTheme),
        cx: &mut Context<'_, Self>,
    ) {
        let before = self.theme.clone();
        change(&mut self.theme);
        if self.theme == before {
            return;
        }
        self.field.follow(self.theme.field().dots(), clock(cx));
        self.knob.follow(self.theme.texture(), clock(cx));
        self.unsaved = self.is_held();
        cx.emit(self.edited());
        cx.notify();
    }

    pub(crate) fn commit(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if std::mem::take(&mut self.unsaved) {
            cx.emit(self.edited());
        }
    }

    fn is_held(&self) -> bool {
        self.field.is_held() || self.wave.is_held() || self.knob.is_held()
    }

    fn edited(&self) -> PickerEvent {
        let theme = self.theme.clone();
        if self.unsaved {
            return PickerEvent::Previewed(theme);
        }
        PickerEvent::Changed(theme)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{App, MouseButton, TestAppContext, point, px};

    use super::*;
    use crate::test_support::{Opened, dots, open};

    fn is_change(event: &PickerEvent) -> bool {
        matches!(event, PickerEvent::Changed(_))
    }

    fn holds_unsaved(editor: &Opened<'_>) -> bool {
        let unsaved = |picker: &ThemePicker, _: &App| picker.unsaved().is_some();
        editor.picker.read_with(editor.window, unsaved)
    }

    #[gpui::test]
    fn a_held_gesture_previews_and_commits_once_on_release(cx: &mut TestAppContext) {
        let mut editor = open(cx, dots(1));
        let slider = editor.center("theme-slider");
        let knob = editor.center("theme-knob-handle");
        let dot = editor.in_field(300.0, 171.0);
        let drags = [
            ("dot", dot, dot - point(px(200.0), px(0.0))),
            ("slider", slider, slider + point(px(60.0), px(0.0))),
            ("knob", knob, knob + point(px(40.0), px(40.0))),
        ];
        for (name, from, to) in drags {
            editor.press(from, MouseButton::Left);
            editor.drag_to(to);
            let held = editor.events();
            let shown = |event: &PickerEvent| matches!(event, PickerEvent::Previewed(_));
            assert!(held.iter().any(shown), "{name}: {held:?}");
            assert!(!held.iter().any(is_change), "{name}: {held:?}");
            assert!(holds_unsaved(&editor), "{name}");
            editor.release(to, MouseButton::Left);
            let released = editor.events();
            let changes = released.iter().filter(|event| is_change(event));
            assert_eq!(changes.count(), 1, "{name}: {released:?}");
            assert!(!holds_unsaved(&editor), "{name}");
        }
    }
}
