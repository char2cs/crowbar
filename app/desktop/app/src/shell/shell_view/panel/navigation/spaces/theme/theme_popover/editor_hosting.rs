use gpui::{AppContext as _, Context};
use gradient::SpaceTheme;
use settings::{Key, Value, Write as _};
use themepicker::{PickerEvent, ThemePicker};
use ui::{Theme, ThemeMode};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::sidebar::file::file_tree_flag::refusal;
use crate::shell::shell_view::panel::navigation::spaces::theme::space_theme::tinting::conditions_of;
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_editor::ThemeEditor;
use crate::shell::shell_view::panel::settings::font::preferences::appearance_settings::{
    MODE, mode_name,
};
use crate::shell::window::notice::notice_key::NoticeKey;

impl ShellView {
    pub(crate) fn theme_editor(
        &self,
        theme: SpaceTheme,
        cx: &mut Context<'_, Self>,
    ) -> ThemeEditor {
        let current = Theme::in_window(self.pane_area.window.window_id(), cx);
        let backing = conditions_of(&current).backing();
        let memory = self.theme_memory.picker;
        let picker = cx.new(|cx| ThemePicker::new(theme, (backing, memory), cx));
        let events = cx.subscribe(&picker, |this, _, event, cx| {
            this.on_picker_event(event, cx);
        });
        ThemeEditor {
            picker,
            _events: events,
        }
    }

    fn on_picker_event(
        &mut self,
        event: &PickerEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            PickerEvent::Tick => self.ports.haptics.tick(),
            PickerEvent::Scheme(mode) => self.save_theme_mode(*mode, cx),
            _ => {},
        }
    }

    fn save_theme_mode(
        &mut self,
        mode: ThemeMode,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(settings) = self.settings_backend() else {
            return;
        };
        let value = Value::Text(mode_name(mode).into());
        if let Err(error) = settings.set(&Key::new(MODE), value) {
            self.show_notice(NoticeKey::Command, refusal(&error), cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_view::test_support::open_shell;
    use crate::system::test_support::RecordingHaptics;

    #[gpui::test]
    fn an_editor_serves_its_picker_wherever_it_is_hosted(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let haptics = Rc::new(RecordingHaptics::default());
        let ticking = Rc::clone(&haptics);
        let editor = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.ports.haptics = ticking;
            shell.theme_editor(SpaceTheme::default(), cx)
        });
        editor.picker.update(&mut opened.window, |_, cx| {
            cx.emit(PickerEvent::Tick);
        });
        opened.window.run_until_parked();
        assert_eq!(haptics.ticks(), 1, "ticked");
    }
}
