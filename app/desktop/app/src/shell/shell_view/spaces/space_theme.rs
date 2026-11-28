use gpui::{App, Context, Entity, Rgba};
use gradient::{Backing, Conditions, Rgb, Scheme, SpaceTheme, Tint};
use store::{SettingsAdapter, StoredTheme};
use themepicker::ThemePicker;
use ui::{Appearance, SpaceTint, Theme, Vibrancy};

use crate::panes::content::single_precision::single_precision;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::spaces::theme_source::ThemeSource;
use crate::shell::window::backdrop::color_of;

pub(crate) fn conditions_of(theme: &Theme) -> Conditions {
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

pub(crate) fn tint_of(tint: &Tint) -> SpaceTint {
    let chrome = match tint.chrome() {
        Scheme::Light => Appearance::Light,
        Scheme::Dark => Appearance::Dark,
    };
    let themed = SpaceTint::of(rgba_of(tint.accent()), chrome)
        .with_solid(rgba_of(tint.solid()))
        .with_pane_alpha(single_precision(tint.pane_alpha()));
    match tint.ink() {
        Some(ink) => themed.with_ink(color_of(ink)),
        None => themed,
    }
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
        let source = self.theme_source(cx);
        let current = *Theme::of(cx);
        let applied = (source.clone(), current);
        if self.theme_memory.applied.as_ref() == Some(&applied) {
            return;
        }
        let space = source.theme();
        let conditions = conditions_of(&current);
        let themed = current.with_tint(tint_of(&Tint::of(&space, conditions)));
        if themed != current {
            themed.install(cx);
        }
        if !source.is_held() {
            self.state.set_theme(themed);
        }
        self.theme_memory.applied = Some((source, themed));
        self.backdrop
            .update(cx, |backdrop, cx| backdrop.show(&space, conditions, cx));
    }

    fn theme_source(
        &mut self,
        cx: &App,
    ) -> ThemeSource {
        let active = self.data.active_project();
        let first_run = self.first_run.picker();
        let edited = first_run.or_else(|| self.popover_picker(active.as_deref()));
        if let Some(held) = edited.and_then(|picker| unsaved_in(picker, cx)) {
            return ThemeSource::Held(held);
        }
        if let Some(picker) = first_run {
            return ThemeSource::Picked(picker.read(cx).theme().clone());
        }
        let settings = self.settings_backend();
        let stored = settings.and_then(|settings| theme_of(&settings, active.as_deref()));
        ThemeSource::Stored(stored)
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
    use gpui::{Hsla, TestAppContext};
    use gradient::readable_on_white;
    use sidebar::{Command, ProjectId, Sink as _};
    use ui::Surface;

    use super::*;
    use crate::shell::shell_view::tests::{Opened, open_shell, open_started_shell, register_chat};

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

    fn primary(opened: &mut Opened) -> Hsla {
        opened
            .window
            .update(|_, cx| Theme::of(cx).palette(Surface::Window).primary())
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
        assert_eq!(primary(&mut opened), hsla_of(accent_of(&second)), "b");
        assert!(tokens_sent(&opened, accent_of(&second)) > sent, "re-sent");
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
