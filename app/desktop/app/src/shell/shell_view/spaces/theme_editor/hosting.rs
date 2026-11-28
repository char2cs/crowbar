use std::rc::Rc;

use gpui::{AppContext as _, Context, Window};
use gradient::{Rgb, SpaceTheme};
use settings::{Key, Value, Write as _};
use themepicker::{PickerEvent, PickerSetup, ThemePicker};
use ui::{Theme, ThemeMode};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::events::pump::drain;
use crate::shell::shell_view::settings::appearance_settings::{MODE, mode_name};
use crate::shell::shell_view::sidebar::file_tree_flag::refusal;
use crate::shell::shell_view::spaces::space_theme::conditions_of;
use crate::shell::shell_view::spaces::theme_editor::{ThemeEditor, color_entry};
use crate::shell::window::notice_key::NoticeKey;

fn show_chosen(
    picker: &mut ThemePicker,
    color: Rgb,
    _: &mut Window,
    cx: &mut Context<'_, ThemePicker>,
) {
    picker.set_chosen(color, cx);
}

impl ShellView {
    pub(crate) fn theme_editor(
        &mut self,
        theme: SpaceTheme,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> ThemeEditor {
        let current = Theme::of(cx);
        let backing = conditions_of(current).backing();
        let setup = PickerSetup::new(backing, color_entry());
        let memory = self.theme_memory.picker;
        let picker = cx.new(|cx| ThemePicker::new(theme, (setup, memory), cx));
        let (picked, chosen) = async_channel::unbounded();
        let events = cx.subscribe(&picker, move |this, _, event, cx| {
            this.on_picker_event(event, &picked, cx);
        });
        let shown = picker.downgrade();
        let answers = cx.spawn_in(window, async move |_, cx| {
            drain(chosen, shown, cx, show_chosen).await;
        });
        ThemeEditor {
            picker,
            colors: Rc::clone(&self.ports.colors),
            _events: events,
            _answers: answers,
        }
    }

    fn on_picker_event(
        &mut self,
        event: &PickerEvent,
        picked: &async_channel::Sender<Rgb>,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            PickerEvent::Tick => self.ports.haptics.tick(),
            PickerEvent::Scheme(mode) => self.save_theme_mode(*mode, cx),
            PickerEvent::ChooseColor(initial) => {
                self.ports.colors.choose(*initial, picked.clone());
            },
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
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_view::tests::open_shell;
    use crate::test_support::{CannedColors, RecordingHaptics};

    #[gpui::test]
    fn an_editor_serves_its_picker_wherever_it_is_hosted(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let haptics = Rc::new(RecordingHaptics::default());
        let colors = Rc::new(CannedColors::answering(Rgb::from([1, 2, 3])));
        let (ticking, choosing) = (Rc::clone(&haptics), Rc::clone(&colors));
        let editor = opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.ports.haptics = ticking;
                shell.ports.colors = choosing;
                shell.theme_editor(SpaceTheme::default(), window, cx)
            });
        editor.picker().update(&mut opened.window, |_, cx| {
            cx.emit(PickerEvent::Tick);
            cx.emit(PickerEvent::ChooseColor(Rgb::from([0, 0, 0])));
        });
        opened.window.run_until_parked();
        assert_eq!(haptics.ticks(), 1, "ticked");
        assert_eq!(colors.asked(), [Rgb::from([0, 0, 0])], "asked");
        assert_eq!(colors.dismissed(), 0, "kept while hosted");
        drop(editor);
        assert_eq!(colors.dismissed(), 1, "let go");
    }
}
