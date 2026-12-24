use gpui::{App, Context, Entity, Rgba};
use gradient::{Backing, Conditions, Fill, Rgb, Scheme, SidebarSide, SpaceTheme, Tint};
use sidebar::DockSide;
use store::{SettingsAdapter, StoredTheme};
use themepicker::ThemePicker;
use ui::{Appearance, SpaceTint, Theme, Vibrancy};

use crate::panes::surface::content::setting::single_precision::single_precision;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_source::ThemeSource;
use crate::shell::window::frame::backdrop::color_of;

const BYTE: f64 = 255.0;

pub(super) fn conditions_of(theme: &Theme) -> Conditions {
    let scheme = match theme.appearance() {
        Appearance::Light => Scheme::Light,
        Appearance::Dark => Scheme::Dark,
    };
    let backing = match theme.vibrancy() {
        Vibrancy::None => Backing::Opaque,
        Vibrancy::Translucent => Backing::Translucent,
    };
    Conditions::new(scheme, backing)
}

fn side_of(docked: DockSide) -> SidebarSide {
    match docked {
        DockSide::Left => SidebarSide::Left,
        DockSide::Right => SidebarSide::Right,
    }
}

fn tint_of(tint: &Tint) -> SpaceTint {
    let chrome = match tint.chrome() {
        Scheme::Light => Appearance::Light,
        Scheme::Dark => Appearance::Dark,
    };
    let themed = SpaceTint::of(rgba_of(tint.accent()), chrome)
        .with_solid(rgba_of(tint.solid()))
        .with_pane_alpha(single_precision(tint.pane_alpha()));
    let Some((ink, muted)) = tint.ink().zip(tint.muted()) else {
        return themed;
    };
    let space = *tint;
    themed
        .with_ink(color_of(ink))
        .with_muted_alpha(single_precision(muted.alpha()))
        .with_signals(move |color| single_precision(space.legible_share(channels_of(color))))
}

fn solved(
    theme: &SpaceTheme,
    conditions: Conditions,
) -> SpaceTint {
    tint_of(&Tint::of(theme, conditions))
}

fn ground_of(
    theme: &SpaceTheme,
    conditions: Conditions,
) -> Rgba {
    let blank = theme.color_count() == 0 && conditions.backing() == Backing::Opaque;
    match gradient::fill(theme, conditions) {
        Fill::Solid(drawn) if blank => color_of(drawn),
        Fill::Solid(_) | Fill::Blend { .. } => rgba_of(Tint::of(theme, conditions).solid()),
    }
}

fn channels_of(color: Rgba) -> gradient::Rgba {
    let channels = [color.r, color.g, color.b].map(|channel| f64::from(channel) * BYTE);
    gradient::Rgba::new(channels, f64::from(color.a))
}

fn rgba_of(color: Rgb) -> Rgba {
    color_of(gradient::Rgba::new(color.channels().map(f64::from), 1.0))
}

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
        let current = *Theme::of(cx);
        let conditions = self.conditions_under_the_sidebar(&current, cx);
        let applied = (source.clone(), current, conditions);
        if self.theme_memory.applied.as_ref() == Some(&applied) {
            return;
        }
        let tints = &mut self.theme_memory.tints;
        let mut worn =
            |space: &SpaceTheme| tints.of((space, conditions), || solved(space, conditions));
        let space = source.theme(active.as_deref());
        let themed = current.with_tint(worn(&space));
        let themed = match source.other(active.as_deref()) {
            Some((other, come)) => themed.crossfading_from(worn(&other), come),
            None => themed,
        };
        if themed != current {
            themed.install(cx);
        }
        if !source.is_held() {
            self.state.set_theme(themed);
        }
        let blend = source.blend();
        self.state.set_sidebar_ground(ground_of(&space, conditions));
        self.theme_memory.applied = Some((source, themed, conditions));
        self.backdrop.update(cx, |backdrop, cx| match blend {
            Some((ends, progress)) => {
                backdrop.blend(&ends, (progress, conditions), cx);
            },
            None => backdrop.show(&space, conditions, cx),
        });
    }

    fn conditions_under_the_sidebar(
        &self,
        theme: &Theme,
        cx: &App,
    ) -> Conditions {
        let sidebar = self.sidebar.read(cx).preferences();
        conditions_of(theme)
            .with_sidebar(side_of(sidebar.side))
            .with_sidebar_width(sidebar.width)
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

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{Hsla, TestAppContext};
    use gradient::readable_on_white;
    use sidebar::{Command, ProjectId, Sink as _};
    use ui::Surface;

    use super::*;
    use crate::shell::shell_view::test_support::{
        Opened, open_shell, open_started_shell, register_chat, view_of, with_changes_panel,
    };

    type Case = (Appearance, Vibrancy, Scheme, Backing);

    const CASES: &[Case] = &[
        (
            Appearance::Light,
            Vibrancy::None,
            Scheme::Light,
            Backing::Opaque,
        ),
        (
            Appearance::Dark,
            Vibrancy::Translucent,
            Scheme::Dark,
            Backing::Translucent,
        ),
    ];

    fn preset_theme(index: usize) -> SpaceTheme {
        let preset = gradient::pages().first().and_then(|page| page.get(index));
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset.expect("a preset"));
        theme
    }

    fn accent_of(theme: &SpaceTheme) -> Rgb {
        let dot = theme.field().dots().first().expect("a colour");
        readable_on_white(dot.color())
    }

    fn hsla_of(color: Rgb) -> Hsla {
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
            .update(|_, cx| Theme::of(cx).palette(Surface::Window).primary())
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

    #[test]
    fn the_window_s_look_gives_the_conditions() {
        for &(appearance, vibrancy, scheme, backing) in CASES {
            let mode = match appearance {
                Appearance::Light => ui::ThemeMode::Light,
                Appearance::Dark => ui::ThemeMode::Dark,
            };
            let theme = Theme::default().with_mode(mode).with_vibrancy(vibrancy);
            let found = conditions_of(&theme);
            assert_eq!(
                (found.scheme(), found.backing()),
                (scheme, backing),
                "{appearance:?}"
            );
        }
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

    #[test]
    fn a_page_in_the_sidebar_stands_on_the_blank_window_or_on_the_tint_s_solid() {
        let blank = [(Scheme::Light, 233.0), (Scheme::Dark, 19.0)];
        for (scheme, shade) in blank {
            let opaque = Conditions::new(scheme, Backing::Opaque);
            let translucent = Conditions::new(scheme, Backing::Translucent);
            let plain = SpaceTheme::default();
            let drawn = color_of(gradient::Rgba::new([shade; 3], 1.0));
            assert_eq!(ground_of(&plain, opaque), drawn, "{scheme:?}");
            let solid = |theme, conditions| rgba_of(Tint::of(theme, conditions).solid());
            assert_eq!(
                ground_of(&plain, translucent),
                solid(&plain, translucent),
                "{scheme:?}"
            );
            let coloured = preset_theme(0);
            assert_eq!(
                ground_of(&coloured, opaque),
                solid(&coloured, opaque),
                "{scheme:?}"
            );
        }
    }

    #[test]
    fn a_tint_carries_the_space_s_colours_into_the_palettes() {
        let dark = Conditions::new(Scheme::Light, Backing::Opaque);
        let theme = preset_theme(0);
        let space = Tint::of(&theme, dark);
        let themed = Theme::default()
            .with_vibrancy(Vibrancy::Translucent)
            .with_tint(tint_of(&space));
        let window = themed.palette(Surface::Window);
        let chrome = themed.palette(Surface::Chrome);
        assert_eq!(window.primary(), hsla_of(space.accent()), "accent");
        let ink = space.ink().expect("a tinted space has ink");
        let [red, ..] = ink.channels();
        let written = Rgba::from(chrome.foreground()).r;
        assert!((f64::from(written) * 255.0 - red).abs() < 0.6, "ink");
        assert_eq!(chrome.sidebar_solid(), hsla_of(space.solid()), "solid");
        let muted = space.muted().expect("a tinted space has muted ink");
        let faded = f64::from(chrome.muted_foreground().a);
        assert!((faded - muted.alpha()).abs() < 1e-6, "muted");
        let alpha = f64::from(window.pane_chrome_bg().a);
        assert!((alpha - space.pane_alpha()).abs() < 1e-6, "pane alpha");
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
            shell.data.commands().dispatch(select).expect("selected");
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
            shell.data.commands().dispatch(select).expect("selected");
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
