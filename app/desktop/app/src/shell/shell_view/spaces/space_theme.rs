use gpui::{App, Context, Entity};
use gradient::SpaceTheme;
use store::{SettingsAdapter, StoredTheme};
use themepicker::ThemePicker;
use ui::{SpaceLook, Theme};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::spaces::theme_source::ThemeSource;

mod tinting;
pub(crate) use tinting::{beside, conditions_of, solved};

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
        let look = SpaceLook::new(worn(&space));
        let look = match source.other(active.as_deref()) {
            Some((other, come)) => look.crossfading_from(worn(&other), come),
            None => look,
        };
        let themed = current.wearing(look);
        if themed != current {
            Theme::wear(self.pane_area.window.window_id(), look, cx);
        }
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
        &mut self,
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

#[cfg(test)]
mod tests {
    use gpui::Window;
    use std::time::Duration;
    use ui::Theme;

    use gpui::{Hsla, Rgba, TestAppContext};
    use gradient::{Rgb, readable_on_white};
    use sidebar::{Command, DockSide, ProjectId, Sink as _};
    use ui::Surface;

    use super::*;
    use crate::shell::shell_view::tests::{Opened, open_shell, open_started_shell, register_chat};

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

    fn save(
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

    fn chrome_ink(opened: &mut Opened) -> Hsla {
        opened
            .window
            .update(|window, cx| Theme::of(window, cx).palette(Surface::Chrome).foreground())
    }

    fn dock(
        opened: &mut Opened,
        side: DockSide,
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.set_sidebar_side(side, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn the_chrome_is_written_for_the_edge_the_sidebar_is_docked_to(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        opened.window.update(|window, cx| {
            let dark = Theme::of(window, cx).with_mode(ui::ThemeMode::Dark);
            dark.install(cx);
        });
        let mut theme = SpaceTheme::default();
        theme.field_mut().place(gradient::Point::new(121.0, 84.0));
        theme.field_mut().add();
        theme.set_opacity(0.8);
        save(&mut opened, "a", &theme);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&["a"]);
        });
        opened.window.run_until_parked();
        let on_the_left = chrome_ink(&mut opened);
        dock(&mut opened, DockSide::Right);
        let on_the_right = chrome_ink(&mut opened);
        assert!(
            (on_the_left.l - on_the_right.l).abs() > 0.5,
            "{on_the_left:?} {on_the_right:?}"
        );
    }

    fn sidebar_edge(opened: &mut Opened) -> gpui::Point<gpui::Pixels> {
        let read = |shell: &ShellView, cx: &App| shell.sidebar.read(cx).preferences().width;
        let width = opened.shell.read_with(&opened.window, read);
        gpui::point(gpui::px(width), gpui::px(300.0))
    }

    fn drag_the_sidebar_to(
        opened: &mut Opened,
        x: f32,
    ) {
        let from = sidebar_edge(opened);
        let to = gpui::point(gpui::px(x), from.y);
        let (left, none) = (gpui::MouseButton::Left, gpui::Modifiers::none());
        opened.window.simulate_mouse_down(from, left, none);
        opened.window.simulate_mouse_move(to, left, none);
        opened.window.simulate_mouse_up(to, left, none);
        opened.window.run_until_parked();
        assert_eq!(sidebar_edge(opened).x, to.x, "resized");
    }

    fn behind_the_sidebar(opened: &mut Opened) -> Hsla {
        opened.window.update(|window, cx| {
            Theme::of(window, cx)
                .palette(Surface::Chrome)
                .sidebar_solid()
        })
    }

    #[gpui::test]
    fn the_chrome_is_written_again_for_the_width_the_sidebar_is_left_at(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        register_chat(&mut opened);
        let mut theme = SpaceTheme::default();
        theme.field_mut().place(gradient::Point::new(121.0, 84.0));
        theme.field_mut().add();
        theme.set_opacity(0.8);
        save(&mut opened, "a", &theme);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&["a"]);
        });
        opened.window.run_until_parked();
        let narrow = behind_the_sidebar(&mut opened);
        drag_the_sidebar_to(&mut opened, 560.0);
        assert_ne!(behind_the_sidebar(&mut opened), narrow);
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

    fn solid_fills_at(
        window: &mut Window,
        (x, y): (f32, f32),
    ) -> Vec<f32> {
        let scale = window.scale_factor();
        let at = gpui::point(gpui::px(x).scale(scale), gpui::px(y).scale(scale));
        window
            .painted_quads()
            .into_iter()
            .filter(|quad| {
                quad.bounds
                    .intersect(&quad.content_mask.bounds)
                    .contains(&at)
            })
            .filter_map(|quad| quad.background.as_solid())
            .map(|fill| fill.a)
            .filter(|alpha| *alpha > 0.0)
            .collect()
    }

    #[gpui::test]
    fn a_see_through_window_paints_nothing_solid_behind_its_sidebar_or_panes(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let see_through = Theme::default()
            .with_mode(ui::ThemeMode::Dark)
            .with_vibrancy(ui::Vibrancy::Translucent);
        opened.window.update(|_, cx| see_through.install(cx));
        opened
            .shell
            .update(&mut opened.window, ShellView::apply_space_theme);
        opened.window.run_until_parked();
        let [sidebar, pane] = opened.window.update(|window, _| {
            let size = window.viewport_size();
            let (width, height) = (f32::from(size.width), f32::from(size.height));
            [(4.0, height - 4.0), (width * 0.75, height / 2.0)].map(|at| solid_fills_at(window, at))
        });
        for fills in [sidebar, pane] {
            assert!(!fills.is_empty(), "a wash is there");
            assert!(fills.iter().all(|alpha| *alpha < 1.0), "{fills:?}");
        }
    }
}
