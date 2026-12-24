use gpui::{App, Context, Entity};
use gradient::SpaceTheme;
use store::{SettingsAdapter, StoredTheme};
use themepicker::ThemePicker;
use ui::{SpaceLook, Theme};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::spaces::theme::space_theme::tinting::{
    beside, ground_of, mixed, solved,
};
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_source::ThemeSource;

fn theme_of(
    settings: &SettingsAdapter,
    active: Option<&str>,
) -> Option<StoredTheme> {
    let remembered = active.map(|space| store::remember_space(settings, space));
    if let Some(Err(error)) = remembered {
        tracing::warn!(%error, "the shown space was not remembered");
    }
    store::stored_theme(settings, active)
}

impl ShellView {
    pub(crate) fn apply_space_theme(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let active = self.data.active_project();
        let source = self.theme_source(active.as_deref(), cx);
        let current = Theme::in_window(self.pane_area.window.window_id(), cx);
        let conditions = beside(&current, &self.sidebar.read(cx).preferences());
        let applied = (source.clone(), current, conditions);
        if self.theme_memory.applied.as_ref() == Some(&applied) {
            return;
        }
        let tints = &mut self.theme_memory.tints;
        let mut worn =
            |space: &SpaceTheme| tints.of((space, conditions), || solved(space, conditions));
        let space = source.theme(active.as_deref());
        let other = source.other(active.as_deref());
        let look = SpaceLook::new(worn(&space));
        let look = match &other {
            Some((other, come)) => look.crossfading_from(worn(other), *come),
            None => look,
        };
        let themed = current.wearing(look);
        if themed != current {
            Theme::wear(self.pane_area.window.window_id(), look, cx);
        }
        let ground = ground_of(&space, conditions);
        let ground = match &other {
            Some((other, come)) => mixed(ground_of(other, conditions), ground, *come),
            None => ground,
        };
        self.state.set_sidebar_ground(ground);
        if !source.is_held() {
            self.sync(cx);
        }
        let blend = source.blend();
        self.theme_memory.applied = Some((source, themed, conditions));
        self.backdrop.update(cx, |backdrop, cx| match blend {
            Some((ends, progress)) => {
                backdrop.blend(&ends, (progress, conditions), cx);
            },
            None => backdrop.show(&space, conditions, cx),
        });
        self.dress_pips(cx);
    }

    pub(crate) fn follow_slide(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let sliding = self.sidebar.read(cx).space_blend(cx).is_some();
        if sliding || self.theme_memory.is_sliding() {
            self.apply_space_theme(cx);
        }
    }

    fn theme_source(
        &self,
        active: Option<&str>,
        cx: &App,
    ) -> ThemeSource {
        let first_run = self.first_run.picker();
        let edited = first_run.or_else(|| self.popover_picker(active));
        if let Some(held) = edited.and_then(|picker| unsaved_in(picker, cx)) {
            return ThemeSource::Held(held);
        }
        if let Some(picker) = first_run {
            return ThemeSource::Picked(picker.read(cx).theme().clone());
        }
        let Some(settings) = self.settings_backend() else {
            return ThemeSource::Stored(None);
        };
        let stored = theme_of(&settings, active);
        let Some(blend) = self.sidebar.read(cx).space_blend(cx) else {
            return ThemeSource::Stored(stored);
        };
        let ends =
            [&blend.from, &blend.to].map(|end| store::stored_theme(&settings, Some(end.as_str())));
        ThemeSource::Sliding(blend, ends)
    }
}

fn unsaved_in(
    picker: &Entity<ThemePicker>,
    cx: &App,
) -> Option<SpaceTheme> {
    picker.read(cx).unsaved().cloned()
}

mod contrast;
mod dock;
pub(crate) mod tinting;

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{Hsla, Rgba, TestAppContext};
    use gradient::{Rgb, readable_on_white};
    use sidebar::{Command, ProjectId, Sink as _};
    use ui::Surface;

    use super::*;
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, open_shell, open_started_shell, register_chat, view_of, with_changes_panel,
    };

    pub(super) fn preset_theme(index: usize) -> SpaceTheme {
        let preset = gradient::pages().first().and_then(|page| page.get(index));
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset.expect("a preset"));
        theme
    }

    fn accent_of(theme: &SpaceTheme) -> Rgb {
        let dot = theme.field().dots().first().expect("a colour");
        readable_on_white(dot.color())
    }

    pub(super) fn hsla_of(color: Rgb) -> Hsla {
        let [r, g, b] = color.channels().map(|channel| f32::from(channel) / 255.0);
        Hsla::from(Rgba { r, g, b, a: 1.0 })
    }

    const SLIDE: Duration = Duration::from_millis(300);

    fn pass(
        opened: &mut Opened,
        span: Duration,
    ) {
        opened.window.executor().advance_clock(span);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.sidebar.update(cx, |_, cx| cx.notify());
        });
        opened.window.run_until_parked();
    }

    fn primary(opened: &mut Opened) -> Hsla {
        opened
            .window
            .update(|window, cx| Theme::of(window, cx).palette(Surface::Window).primary())
    }

    pub(super) fn save(
        opened: &mut Opened,
        space: &str,
        theme: &SpaceTheme,
    ) {
        opened.shell.update(&mut opened.window, |shell, _| {
            let settings = shell.settings_backend().expect("settings");
            store::save_space_theme(&settings, space, theme).expect("saved");
        });
        opened.window.run_until_parked();
    }

    fn tokens_sent(
        opened: &Opened,
        color: Rgb,
    ) -> usize {
        let [red, green, blue] = color.channels();
        let wanted = format!("#{red:02x}{green:02x}{blue:02x}");
        let carries = |call: &&webview::Call| matches!(call, webview::Call::Eval { script, .. } if script.contains(&wanted));
        opened.mock.calls().iter().filter(carries).count()
    }

    #[gpui::test]
    fn a_sidebar_panel_s_page_stands_on_what_the_window_draws_there(cx: &mut TestAppContext) {
        let (mut opened, pane) = with_changes_panel(cx);
        let view = view_of(&mut opened, &pane);
        let mut painted = opened
            .mock
            .calls()
            .into_iter()
            .filter_map(|call| match call {
                webview::Call::Create { id, background, .. } if id == view => background,
                webview::Call::SetBackground { id, color } if id == view => Some(color),
                _ => None,
            });
        let drawn = painted.next_back().expect("a painted view");
        assert_eq!((drawn.red, drawn.green, drawn.blue), (233, 233, 233));
    }

    fn ground_shown(
        opened: &Opened,
        view: webview::Id,
    ) -> (u8, u8, u8) {
        let mut painted = opened
            .mock
            .calls()
            .into_iter()
            .filter_map(|call| match call {
                webview::Call::SetBackground { id, color } if id == view => Some(color),
                _ => None,
            });
        let last = painted.next_back().expect("a painted view");
        (last.red, last.green, last.blue)
    }

    #[gpui::test]
    fn a_sidebar_panel_s_page_blends_its_colour_in_step_with_a_space_switch(
        cx: &mut TestAppContext
    ) {
        let (mut opened, pane) = with_changes_panel(cx);
        let view = view_of(&mut opened, &pane);
        save(&mut opened, SPACE, &preset_theme(0));
        save(&mut opened, "b", &preset_theme(3));
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE, "b"]);
        });
        opened.window.run_until_parked();
        pass(&mut opened, SLIDE);
        let from = ground_shown(&opened, view);
        opened.shell.update(&mut opened.window, |shell, _| {
            let select = Command::SelectProject(ProjectId::from("b"));
            shell
                .data
                .commands(store::Follower::MAIN)
                .dispatch(select)
                .expect("selected");
        });
        opened.window.run_until_parked();
        pass(&mut opened, SLIDE / 8);
        let between = ground_shown(&opened, view);
        pass(&mut opened, SLIDE);
        let landed = ground_shown(&opened, view);
        assert_ne!(from, landed, "two grounds");
        assert!(
            ![from, landed].contains(&between),
            "{from:?} {between:?} {landed:?}"
        );
    }

    #[gpui::test]
    fn switching_space_installs_that_spaces_accent(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        let (first, second) = (preset_theme(0), preset_theme(3));
        assert_ne!(accent_of(&first), accent_of(&second), "two accents");
        save(&mut opened, "a", &first);
        save(&mut opened, "b", &second);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&["a", "b"]);
        });
        opened.window.run_until_parked();
        assert_eq!(primary(&mut opened), hsla_of(accent_of(&first)), "a");
        let sent = tokens_sent(&opened, accent_of(&second));
        opened.shell.update(&mut opened.window, |shell, _| {
            let select = Command::SelectProject(ProjectId::from("b"));
            shell
                .data
                .commands(store::Follower::MAIN)
                .dispatch(select)
                .expect("selected");
        });
        opened.window.run_until_parked();
        pass(&mut opened, SLIDE);
        assert_eq!(primary(&mut opened), hsla_of(accent_of(&second)), "b");
        assert!(tokens_sent(&opened, accent_of(&second)) > sent, "re-sent");
    }

    #[gpui::test]
    fn a_space_switch_crossfades_the_colours_and_tells_panes_the_destination_once(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        let (first, second) = (preset_theme(0), preset_theme(3));
        save(&mut opened, "a", &first);
        save(&mut opened, "b", &second);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&["a", "b"]);
        });
        opened.window.run_until_parked();
        let ends = [&first, &second].map(|theme| hsla_of(accent_of(theme)));
        let sent = tokens_sent(&opened, accent_of(&second));
        opened.shell.update(&mut opened.window, |shell, _| {
            let select = Command::SelectProject(ProjectId::from("b"));
            shell
                .data
                .commands(store::Follower::MAIN)
                .dispatch(select)
                .expect("selected");
        });
        opened.window.run_until_parked();
        assert_eq!(primary(&mut opened), ends[0], "nothing snaps");
        assert_eq!(
            tokens_sent(&opened, accent_of(&second)),
            sent + 1,
            "at once"
        );
        pass(&mut opened, SLIDE / 8);
        let between = primary(&mut opened);
        assert!(!ends.contains(&between), "{between:?}");
        pass(&mut opened, SLIDE);
        assert_eq!(primary(&mut opened), ends[1], "landed");
        assert_eq!(tokens_sent(&opened, accent_of(&second)), sent + 1, "once");
        opened.shell.read_with(&opened.window, |shell, _| {
            assert!(!shell.theme_memory.is_sliding());
        });
    }

    #[gpui::test]
    fn the_last_space_s_theme_shows_before_any_space_is_listed(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let theme = preset_theme(1);
        save(&mut opened, "gone", &theme);
        opened.shell.update(&mut opened.window, |shell, _| {
            let settings = shell.settings_backend().expect("settings");
            store::remember_space(&settings, "gone").expect("remembered");
        });
        opened.window.run_until_parked();
        assert_eq!(primary(&mut opened), hsla_of(accent_of(&theme)));
    }
}
