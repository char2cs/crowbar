use gpui::{Hsla, Rgba};

use crate::foundation::design::theme::Theme;
use crate::foundation::design::theme::palette::Palette;
use crate::foundation::design::theme::scheme::appearance::Appearance;
use crate::foundation::design::theme::scheme::vibrancy::Vibrancy;
use crate::foundation::design::theme::tint::space_tint::SpaceTint;
use crate::foundation::design::theme::tint::surface::Surface;

const MUTED_INK_ALPHA: f32 = 0.62;
const HOVER_STEP: f32 = 0.124;
const CLEAR: Rgba = Rgba {
    r: 0.0,
    g: 0.0,
    b: 0.0,
    a: 0.0,
};

fn gentle(
    wash: Rgba,
    ground: Rgba,
) -> Rgba {
    let headroom = 1.0 - ground.r.min(ground.g).min(ground.b);
    Rgba {
        a: wash.a.min(HOVER_STEP / headroom.max(HOVER_STEP)),
        ..wash
    }
}

impl Theme {
    pub fn ink(&self) -> Hsla {
        self.palette(Surface::Window).foreground()
    }

    pub fn ground_color(&self) -> Hsla {
        let space = self.palette(Surface::Chrome).sidebar_solid();
        space.blend(self.palette(Surface::Ground).pane_chrome_bg())
    }

    pub fn palette(
        &self,
        surface: Surface,
    ) -> Palette {
        let worn = self.worn_palette(surface);
        self.crossfade.map_or(worn, |(tint, progress)| {
            let left = self.with_tint(tint).worn_palette(surface);
            left.toward(worn, progress)
        })
    }

    fn worn_palette(
        &self,
        surface: Surface,
    ) -> Palette {
        let worn = match surface {
            Surface::Window => self.window_palette(),
            Surface::Chrome => self.chrome_palette(),
            Surface::Ground => self.ground_palette(),
        };
        self.contrast.of(&worn)
    }

    fn ground_palette(&self) -> Palette {
        let ink = self.tint.and_then(SpaceTint::ink);
        if ink.is_none() || self.vibrancy == Vibrancy::Veiled {
            return self.pane_palette(self.vibrancy);
        }
        self.chrome_palette()
    }

    fn window_palette(&self) -> Palette {
        let vibrancy = match self.vibrancy {
            Vibrancy::Veiled => Vibrancy::None,
            seen => seen,
        };
        self.pane_palette(vibrancy)
    }

    fn pane_palette(
        &self,
        vibrancy: Vibrancy,
    ) -> Palette {
        let base = Palette::base(self.appearance());
        self.tint.map_or(base, |tint| {
            let seen = tint.on_window(&base, (vibrancy, self.appearance()));
            tint.accented(&seen, self.appearance())
        })
    }

    fn signalled(
        &self,
        base: &Palette,
    ) -> Palette {
        let worn = self
            .tint
            .and_then(|tint| Some((tint.signals()?, tint.chrome())));
        worn.map_or(*base, |(signals, chrome)| signals.on(*base, chrome))
    }

    fn chrome_palette(&self) -> Palette {
        let window = self.pane_palette(self.vibrancy);
        let base = Palette::base(self.tint.map_or(self.appearance(), SpaceTint::chrome));
        let ink = self.tint.and_then(SpaceTint::ink);
        let ink = ink.unwrap_or(base.foreground);
        let selected = match self.appearance() {
            Appearance::Light => window.sidebar_selected,
            Appearance::Dark => window.pane_chrome_bg,
        };
        let solid = self.tint.and_then(SpaceTint::solid);
        let muted = self.tint.and_then(SpaceTint::muted_alpha);
        let muted = Rgba {
            a: muted.unwrap_or(MUTED_INK_ALPHA),
            ..ink
        };
        let base = self.signalled(&base);
        let chrome = Palette {
            background: CLEAR,
            chrome_bg: CLEAR,
            sidebar: CLEAR,
            foreground: ink,
            sidebar_foreground: ink,
            muted_foreground: muted,
            sidebar_selected: selected,
            sidebar_selected_foreground: window.sidebar_selected_foreground,
            sidebar_solid: solid.unwrap_or(base.sidebar_solid),
            sidebar_tab_hover: gentle(base.sidebar_tab_hover, solid.unwrap_or(base.sidebar_solid)),
            ..base
        };
        self.tint.map_or(chrome, |tint| tint.on_chrome(&chrome))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Hsla, Rgba};

    use super::*;
    use crate::foundation::design::theme::palette::hex::hex;
    use crate::foundation::design::theme::scheme::theme_mode::ThemeMode;
    use crate::foundation::design::theme::themes::SpaceLook;

    const ACCENT: u32 = 0x3366_99ff;
    const INK: u32 = 0x2211_33ff;

    type Read = fn(&Palette) -> Hsla;
    type Wanted = (u32, Option<f32>);
    type Case = (&'static str, fn() -> Theme, Read, Wanted);

    const WINDOW_CASES: &[Case] = &[
        (
            "untinted pane",
            light,
            Palette::pane_chrome_bg,
            (0xfcfc_faff, None),
        ),
        (
            "untinted see-through",
            light_clear,
            Palette::pane_chrome_bg,
            (0xfcfc_faff, None),
        ),
        (
            "untinted accent",
            light,
            Palette::primary,
            (0x606c_38ff, None),
        ),
        (
            "pane alpha",
            tinted_clear,
            Palette::pane_chrome_bg,
            (0xfcfc_faff, Some(0.75)),
        ),
        (
            "pane background",
            tinted_clear,
            Palette::pane_background,
            (0xfcfc_faff, None),
        ),
        ("accent", tinted_clear, Palette::primary, (ACCENT, None)),
        (
            "on accent",
            tinted_clear,
            Palette::primary_foreground,
            (0xffff_ffff, None),
        ),
        (
            "secondary",
            tinted_clear,
            Palette::secondary,
            (ACCENT, None),
        ),
        (
            "opaque window",
            tinted,
            Palette::pane_chrome_bg,
            (0xfcfc_faff, None),
        ),
    ];

    const CHROME_CASES: &[Case] = &[
        ("ink", dark_chrome, Palette::foreground, (INK, None)),
        (
            "sidebar ink",
            dark_chrome,
            Palette::sidebar_foreground,
            (INK, None),
        ),
        (
            "muted ink",
            dark_chrome,
            Palette::muted_foreground,
            (INK, Some(0.62)),
        ),
        (
            "dark hover",
            dark_chrome,
            Palette::sidebar_element_hover,
            (0xffff_ff17, None),
        ),
        (
            "dark tab hover",
            dark_chrome,
            Palette::sidebar_tab_hover,
            (0xffff_ff1f, None),
        ),
        (
            "selected stays light",
            dark_chrome,
            Palette::sidebar_selected,
            (0xfcfc_faff, None),
        ),
        (
            "light hover",
            tinted,
            Palette::sidebar_element_hover,
            (0x0000_0014, None),
        ),
        (
            "light tab hover",
            tinted,
            Palette::sidebar_tab_hover,
            (0xffff_ff80, None),
        ),
        ("no ink", light, Palette::foreground, (0x1b1b_19ff, None)),
        (
            "no ink, muted",
            light,
            Palette::muted_foreground,
            (0x1b1b_19ff, Some(0.62)),
        ),
    ];

    const SIGNALS: [Read; 1] = [Palette::destructive];

    fn colour(value: u32) -> Hsla {
        Hsla::from(hex(value))
    }

    fn wanted((value, alpha): Wanted) -> Hsla {
        let exact = hex(value);
        Hsla::from(Rgba {
            a: alpha.unwrap_or(exact.a),
            ..exact
        })
    }

    fn tint(chrome: Appearance) -> SpaceTint {
        SpaceTint::of(hex(ACCENT), chrome)
            .with_ink(hex(INK))
            .with_pane_alpha(0.75)
    }

    #[test]
    fn a_crossfade_runs_every_colour_from_the_left_tint_to_the_worn_one() {
        let left = tint(Appearance::Light);
        let worn = SpaceTint::of(hex(0xff00_00ff), Appearance::Dark).with_ink(hex(INK));
        let between =
            |progress| light().wearing(SpaceLook::new(worn).crossfading_from(left, progress));
        for surface in [Surface::Window, Surface::Chrome] {
            let from = light().with_tint(left).palette(surface);
            let to = light().with_tint(worn).palette(surface);
            assert_eq!(
                between(0.0).palette(surface).foreground(),
                from.foreground()
            );
            assert_eq!(between(1.0).palette(surface), to, "{surface:?}");
            assert_eq!(between(0.5).settled().palette(surface), to, "{surface:?}");
            let half = between(0.5).palette(surface);
            let red = |palette: &Palette| Rgba::from(palette.primary()).r;
            let mid = f32::midpoint(red(&from), red(&to));
            assert!(
                (red(&half) - mid).abs() < 0.01,
                "{surface:?}: {}",
                red(&half)
            );
            assert_eq!(half.background(), from.toward(to, 0.5).background());
        }
    }

    fn light() -> Theme {
        Theme::default().with_mode(ThemeMode::Light)
    }

    fn light_clear() -> Theme {
        light().with_vibrancy(Vibrancy::Translucent)
    }

    fn tinted() -> Theme {
        light().with_tint(tint(Appearance::Light))
    }

    fn tinted_clear() -> Theme {
        tinted().with_vibrancy(Vibrancy::Translucent)
    }

    fn dark_chrome() -> Theme {
        light().with_tint(tint(Appearance::Dark))
    }

    fn check(
        surface: Surface,
        cases: &[Case],
    ) {
        for &(name, theme, read, expected) in cases {
            assert_eq!(read(&theme().palette(surface)), wanted(expected), "{name}");
        }
    }

    #[test]
    fn the_window_surface_takes_the_accent_and_a_see_through_pane_its_alpha() {
        check(Surface::Window, WINDOW_CASES);
    }

    #[test]
    fn the_chrome_surface_wears_the_tint_s_ink_and_appearance() {
        check(Surface::Chrome, CHROME_CASES);
    }

    #[test]
    fn the_ground_is_the_chrome_s_in_a_space_with_an_ink_and_the_window_s_without() {
        let plain = SpaceTint::of(hex(ACCENT), Appearance::Dark);
        let cases = [
            (light(), Surface::Window),
            (light().with_tint(plain), Surface::Window),
            (tinted(), Surface::Chrome),
            (dark_chrome(), Surface::Chrome),
        ];
        for (theme, alike) in cases {
            assert_eq!(theme.palette(Surface::Ground), theme.palette(alike));
        }
    }

    #[test]
    fn a_veil_lies_on_the_ground_and_the_window_has_the_desktop_s_colors() {
        for appearance in [Appearance::Light, Appearance::Dark] {
            let mode = match appearance {
                Appearance::Light => ThemeMode::Light,
                Appearance::Dark => ThemeMode::Dark,
            };
            let solid = hex(0x2233_44ff);
            let desktop = light()
                .with_mode(mode)
                .with_tint(tint(appearance).with_solid(solid));
            let phone = desktop.with_vibrancy(Vibrancy::Veiled);
            let window = phone.palette(Surface::Window);
            assert_eq!(window, desktop.palette(Surface::Window), "{mode:?}");
            let ground = phone.palette(Surface::Ground);
            assert!((ground.pane_chrome_bg().a - 0.75).abs() < 0.001, "{mode:?}");
            let through = Hsla::from(solid).blend(ground.pane_chrome_bg());
            assert_eq!(phone.ground_color(), through, "{mode:?}");
        }
    }

    #[test]
    fn nothing_solid_is_painted_under_the_chrome_but_the_flat_sidebar_fill() {
        let solid = hex(0x2233_44ff);
        let plain = light().palette(Surface::Chrome);
        let tinted = light()
            .with_tint(tint(Appearance::Light).with_solid(solid))
            .palette(Surface::Chrome);
        for palette in [plain, tinted] {
            let washes = [palette.background(), palette.chrome_bg(), palette.sidebar()];
            assert!(washes.iter().all(|wash| wash.a == 0.0), "{washes:?}");
        }
        assert_eq!(plain.sidebar_solid(), colour(0xf0f0_f4ff), "untinted");
        assert_eq!(tinted.sidebar_solid(), Hsla::from(solid), "tinted");
    }

    #[test]
    fn the_chrome_wears_the_muted_ink_and_signals_it_is_given() {
        let given = tint(Appearance::Dark)
            .with_muted_alpha(0.8)
            .with_signals(|_| 1.0);
        let theme = light().with_tint(given);
        let chrome = theme.palette(Surface::Chrome);
        let muted = wanted((INK, Some(0.8)));
        assert_eq!(chrome.muted_foreground(), muted, "muted");
        let window = theme.palette(Surface::Window);
        for read in SIGNALS {
            assert!(read(&chrome).l > 0.99, "{:?}", read(&chrome));
            assert_eq!(read(&window), read(&light().palette(Surface::Window)));
        }
    }

    const ACCENTS: [Read; 7] = [
        Palette::primary,
        Palette::secondary,
        Palette::pane_accent,
        Palette::editor_selection,
        Palette::sidebar_drop_line,
        Palette::sidebar_drop_nest,
        Palette::sidebar_drop_nest_edge,
    ];

    fn assert_no_default_accent(
        mode: ThemeMode,
        surface: Surface,
    ) {
        let plain = Theme::default().with_mode(mode);
        let appearance = plain.appearance();
        let themed = plain.with_tint(tint(appearance)).palette(surface);
        let default = plain.palette(surface);
        for (index, read) in ACCENTS.into_iter().enumerate() {
            assert_ne!(
                read(&themed),
                read(&default),
                "{mode:?} {surface:?} {index}"
            );
        }
    }

    #[test]
    fn no_accent_of_a_coloured_space_stays_the_default_green() {
        for mode in [ThemeMode::Light, ThemeMode::Dark] {
            assert_no_default_accent(mode, Surface::Window);
            assert_no_default_accent(mode, Surface::Chrome);
        }
    }

    #[test]
    fn a_dark_app_selects_a_row_with_the_tinted_pane_fill() {
        let theme = Theme::default()
            .with_tint(tint(Appearance::Dark))
            .with_vibrancy(Vibrancy::Translucent);
        let selected = theme.palette(Surface::Chrome).sidebar_selected();
        assert_eq!(selected, theme.palette(Surface::Window).pane_chrome_bg());
        assert_eq!(selected, wanted((0x1c1c_1aff, Some(0.75))));
        let flat = theme.palette(Surface::Chrome).sidebar_solid();
        assert!((flat.a - 1.0).abs() < f32::EPSILON, "{flat:?}");
    }
}
