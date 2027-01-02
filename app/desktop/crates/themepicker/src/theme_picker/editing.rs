use gpui::Context;
use gradient::{SpaceTheme, Touch};

use crate::picker_event::PickerEvent;
use crate::theme_picker::{ThemePicker, clock};

impl ThemePicker {
    pub fn unsaved(&self) -> Option<&SpaceTheme> {
        self.edit.unsaved()
    }

    pub(crate) fn change(
        &mut self,
        change: impl FnOnce(&mut SpaceTheme),
        cx: &mut Context<'_, Self>,
    ) {
        let touch = self.touch();
        if !self.edit.change(touch, change) {
            return;
        }
        self.show_edit(cx);
        let theme = self.edit.theme().clone();
        cx.emit(match touch {
            Touch::Held => PickerEvent::Previewed(theme),
            Touch::LetGo => PickerEvent::Changed(theme),
        });
    }

    pub fn follow(
        &mut self,
        theme: SpaceTheme,
        cx: &mut Context<'_, Self>,
    ) {
        if self.edit.follow(theme) {
            self.show_edit(cx);
        }
    }

    fn show_edit(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let theme = self.edit.theme();
        self.field.follow(theme.field().dots(), clock(cx));
        self.knob.follow(theme.texture(), clock(cx));
        cx.notify();
    }

    pub(crate) fn commit(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(theme) = self.edit.settle() {
            cx.emit(PickerEvent::Changed(theme.clone()));
        }
    }

    fn touch(&self) -> Touch {
        let is_held = [
            self.field.is_held(),
            self.wave.is_held(),
            self.knob.is_held(),
        ];
        if is_held.contains(&true) {
            return Touch::Held;
        }
        Touch::LetGo
    }
}

#[cfg(test)]
mod tests {
    use gpui::{App, MouseButton, TestAppContext, point, px};

    use super::*;
    use crate::test_support::{Opened, dots, open};

    #[gpui::test]
    fn a_theme_from_elsewhere_shows_without_being_told_back(cx: &mut TestAppContext) {
        let mut editor = open(cx, SpaceTheme::default());
        editor.picker.update(editor.window, |picker, cx| {
            picker.follow(dots(1), cx);
        });
        editor.settle();
        assert_eq!(editor.theme(), dots(1));
        assert!(editor.window.debug_bounds("theme-primary").is_some());
        assert_eq!(editor.events(), []);
    }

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
