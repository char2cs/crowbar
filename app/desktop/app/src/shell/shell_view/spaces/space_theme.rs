use gpui::{App, Context, Entity, Rgba};
use gradient::{Backing, Conditions, Rgb, Scheme, SidebarSide, SpaceTheme, Tint};
use sidebar::DockSide;
use store::{SettingsAdapter, StoredTheme};
use themepicker::ThemePicker;
use ui::{Appearance, SpaceTint, Theme, Vibrancy};

use crate::panes::content::single_precision::single_precision;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::spaces::theme_source::ThemeSource;
use crate::shell::window::backdrop::color_of;

const BYTE: f64 = 255.0;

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

fn side_of(docked: DockSide) -> SidebarSide {
    match docked {
        DockSide::Left => SidebarSide::Left,
        DockSide::Right => SidebarSide::Right,
    }
}

pub(crate) fn tint_of(tint: &Tint) -> SpaceTint {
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
    use std::time::Duration;

    use gpui::{Hsla, TestAppContext};
    use gradient::readable_on_white;
    use sidebar::{Command, ProjectId, Sink as _};
    use ui::Surface;

    use super::*;
    use crate::shell::shell_view::test_support::{
        Opened, open_shell, open_started_shell, register_chat,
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
        let muted = space.muted().expect("a tinted space has muted ink");
        let faded = f64::from(chrome.muted_foreground().a);
        assert!((faded - muted.alpha()).abs() < 1e-6, "muted");
        let alpha = f64::from(window.pane_chrome_bg().a);
        assert!((alpha - space.pane_alpha()).abs() < 1e-6, "pane alpha");
    }

    fn rgb_of_hsla(color: Hsla) -> Rgb {
        let color = Rgba::from(color);
        let byte = |channel: f32| {
            let wanted = channel * 255.0;
            (0..=u8::MAX)
                .find(|&step| f32::from(step) + 0.5 > wanted)
                .unwrap_or(u8::MAX)
        };
        Rgb::from([color.r, color.g, color.b].map(byte))
    }

    type Token = fn(&ui::Palette) -> Hsla;

    const SIGNALS: [Token; 7] = [
        ui::Palette::pane_accent,
        ui::Palette::sidebar_count_added,
        ui::Palette::sidebar_count_deleted,
        ui::Palette::git_modified,
        ui::Palette::git_untracked,
        ui::Palette::destructive,
        ui::Palette::warning,
    ];

    fn assert_signals_stand_out(
        preset: &gradient::Preset,
        scheme: Scheme,
    ) {
        let conditions = Conditions::new(scheme, Backing::Opaque);
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset);
        theme.set_opacity(0.8);
        let space = Tint::of(&theme, conditions);
        let chrome = Theme::default().with_tint(tint_of(&space));
        let chrome = chrome.palette(Surface::Chrome);
        for read in SIGNALS {
            let color = rgb_of_hsla(read(&chrome));
            let ratio = gradient::contrast_ratio(color, space.solid());
            assert!(ratio >= 2.9, "{preset:?} {color:?}: {ratio}");
        }
    }

    #[test]
    fn every_signal_on_the_chrome_can_be_told_from_a_themed_window() {
        for preset in gradient::pages().iter().flatten() {
            assert_signals_stand_out(preset, Scheme::Dark);
            assert_signals_stand_out(preset, Scheme::Light);
        }
    }

    const FOUR: [Conditions; 4] = [
        Conditions::new(Scheme::Light, Backing::Translucent),
        Conditions::new(Scheme::Dark, Backing::Translucent),
        Conditions::new(Scheme::Light, Backing::Opaque),
        Conditions::new(Scheme::Dark, Backing::Opaque),
    ];

    fn installed(conditions: Conditions) -> Theme {
        let mode = match conditions.scheme() {
            Scheme::Light => ui::ThemeMode::Light,
            Scheme::Dark => ui::ThemeMode::Dark,
        };
        let vibrancy = match conditions.backing() {
            Backing::Opaque => Vibrancy::None,
            Backing::Translucent => Vibrancy::Translucent,
        };
        Theme::default().with_mode(mode).with_vibrancy(vibrancy)
    }

    fn over(
        top: Hsla,
        ground: Rgb,
    ) -> Rgb {
        let top = Rgba::from(top);
        let under = ground.channels().map(|channel| f32::from(channel) / 255.0);
        let [r, g, b] = [(top.r, under[0]), (top.g, under[1]), (top.b, under[2])]
            .map(|(over, under)| over * top.a + under * (1.0 - top.a));
        rgb_of_hsla(Hsla::from(Rgba { r, g, b, a: 1.0 }))
    }

    fn ratio(
        text: Hsla,
        ground: Rgb,
    ) -> f64 {
        gradient::contrast_ratio(over(text, ground), ground)
    }

    fn assert_text_reads(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) {
        let space = Tint::of(theme, conditions);
        let themed = installed(conditions).with_tint(tint_of(&space));
        let chrome = themed.palette(Surface::Chrome);
        let window = themed.palette(Surface::Window);
        let ground = space.solid();
        let field = over(chrome.sidebar_element_hover(), ground);
        let selected = over(chrome.sidebar_selected(), ground);
        let pane = over(window.pane_chrome_bg(), ground);
        let found = [
            ("text", ratio(chrome.foreground(), ground), 4.5),
            ("placeholder", ratio(chrome.muted_foreground(), field), 3.7),
            (
                "selected",
                ratio(chrome.sidebar_selected_foreground(), selected),
                4.5,
            ),
            ("pane", ratio(window.foreground(), pane), 4.5),
            ("pane muted", ratio(window.muted_foreground(), pane), 3.0),
        ];
        let low = found.iter().find(|&&(_, ratio, floor)| ratio < floor);
        assert_eq!(low, None, "{theme:?} {conditions:?}: {found:?}");
    }

    #[test]
    fn every_surface_s_text_reads_over_a_single_colour_theme() {
        let presets = gradient::pages().iter().flatten();
        let single = presets.filter(|preset| preset.swatch().len() == 1);
        let themes = single.flat_map(|preset| [0.30, 0.55, 0.8].map(|at| worn(preset, at)));
        let cases = themes.flat_map(|theme| FOUR.map(|conditions| (theme.clone(), conditions)));
        for (theme, conditions) in cases {
            assert_text_reads(&theme, conditions);
        }
    }

    fn assert_hover_is_subtle(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) {
        let space = Tint::of(theme, conditions);
        let themed = installed(conditions).with_tint(tint_of(&space));
        let chrome = themed.palette(Surface::Chrome);
        let ground = space.solid();
        let hovered = over(chrome.sidebar_tab_hover(), ground);
        let pairs = ground.channels().into_iter().zip(hovered.channels());
        let step = pairs.map(|(a, b)| a.abs_diff(b)).max();
        assert!(
            step <= Some(32),
            "{theme:?} {conditions:?}: {ground:?} {hovered:?}"
        );
        let label = gradient::contrast_ratio(over(chrome.foreground(), hovered), hovered);
        assert!(label >= 3.0, "{theme:?} {conditions:?}: {label}");
    }

    #[test]
    fn a_hovered_tab_only_lifts_its_ground_a_little_and_still_reads() {
        let presets = gradient::pages().iter().flatten();
        let themes = presets.flat_map(|preset| [0.30, 0.55, 0.8].map(|at| worn(preset, at)));
        let cases = themes.flat_map(|theme| FOUR.map(|conditions| (theme.clone(), conditions)));
        for (theme, conditions) in cases {
            assert_hover_is_subtle(&theme, conditions);
        }
    }

    fn worn(
        preset: &gradient::Preset,
        opacity: f64,
    ) -> SpaceTheme {
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset);
        theme.set_opacity(opacity);
        theme
    }

    fn chrome_ink(opened: &mut Opened) -> Hsla {
        opened
            .window
            .update(|_, cx| Theme::of(cx).palette(Surface::Chrome).foreground())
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
        opened.window.update(|_, cx| {
            let dark = Theme::of(cx).with_mode(ui::ThemeMode::Dark);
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
        opened
            .window
            .update(|_, cx| Theme::of(cx).palette(Surface::Chrome).sidebar_solid())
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
