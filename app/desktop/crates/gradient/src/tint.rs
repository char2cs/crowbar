mod ground;
mod painted;

use crate::backdrop::{Conditions, Scheme, Strength};
use crate::color_dot::ColorDot;
use crate::rgb::{Rgb, Rgba, readable_on_white};
use crate::space_theme::SpaceTheme;
use ground::Ground;
use painted::Painted;

const MOSS: Rgb = Rgb::new(96, 108, 56);
const LIGHT_SOLID: Rgb = Rgb::new(240, 240, 244);
const DARK_SOLID: Rgb = Rgb::new(23, 23, 26);
const LIGHT_PANE_FLOOR: f64 = 0.72;
const LIGHT_PANE_RISE: f64 = 0.18;
const DARK_PANE_FLOOR: f64 = 0.66;
const DARK_PANE_RISE: f64 = 0.24;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Tint {
    accent: Rgb,
    ink: Option<Rgba>,
    muted: Option<Rgba>,
    ground: Option<Ground>,
    chrome: Scheme,
    solid: Rgb,
    pane_alpha: f64,
}

impl Tint {
    pub fn of(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) -> Self {
        let primary = theme.field().dots().first().copied().map(ColorDot::color);
        let dominant = primary.unwrap_or(MOSS);
        let strength = Strength::of(theme.opacity(), conditions.backing());
        let scheme = conditions.scheme();
        let untinted = Self {
            accent: readable_on_white(dominant),
            ink: None,
            muted: None,
            ground: None,
            chrome: scheme,
            solid: plain_solid(scheme),
            pane_alpha: pane_alpha(scheme, strength.share()),
        };
        if theme.color_count() == 0 {
            return untinted;
        }
        untinted.tinted(dominant, &Painted::of(theme, conditions))
    }

    pub fn accent(self) -> Rgb {
        self.accent
    }

    pub fn ink(self) -> Option<Rgba> {
        self.ink
    }

    pub fn muted(self) -> Option<Rgba> {
        self.muted
    }

    pub fn legible_share(
        self,
        color: Rgba,
    ) -> f64 {
        let color = Rgb::rounded(color.channels());
        self.ground
            .map_or(0.0, |ground| ground.legible_share(color))
    }

    pub fn chrome(self) -> Scheme {
        self.chrome
    }

    pub fn solid(self) -> Rgb {
        self.solid
    }

    pub fn pane_alpha(self) -> f64 {
        self.pane_alpha
    }

    fn tinted(
        self,
        dominant: Rgb,
        painted: &Painted,
    ) -> Self {
        let ground = Ground::of(painted);
        let ink = ground.ink(dominant);
        Self {
            ink: Some(ink),
            muted: Some(ground.muted(ink)),
            ground: Some(ground),
            chrome: ground.chrome(),
            solid: painted.behind_sidebar(),
            ..self
        }
    }
}

fn plain_solid(scheme: Scheme) -> Rgb {
    match scheme {
        Scheme::Light => LIGHT_SOLID,
        Scheme::Dark => DARK_SOLID,
    }
}

fn pane_alpha(
    scheme: Scheme,
    share: f64,
) -> f64 {
    let (floor, rise) = match scheme {
        Scheme::Light => (LIGHT_PANE_FLOOR, LIGHT_PANE_RISE),
        Scheme::Dark => (DARK_PANE_FLOOR, DARK_PANE_RISE),
    };
    floor + rise * (share * share)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::backdrop::{Backing, SidebarSide, base_tint};
    use crate::color_dot::Point;
    use crate::preset::{Preset, pages};
    use crate::rgb::contrast_ratio;
    use crate::test_support::{near, theme};

    type Chrome = ([u8; 3], f64, [Scheme; 4]);

    const WINDOW: [f64; 2] = [1440.0, 900.0];
    const SHADES: [u8; 5] = [0, 64, 128, 192, 255];
    const OPACITIES: [f64; 3] = [0.30, 0.55, 0.8];
    const FOUR: [Conditions; 4] = [
        Conditions::new(Scheme::Light, Backing::Translucent),
        Conditions::new(Scheme::Dark, Backing::Translucent),
        Conditions::new(Scheme::Light, Backing::Opaque),
        Conditions::new(Scheme::Dark, Backing::Opaque),
    ];

    const CHROME: &[Chrome] = {
        use Scheme::{Dark as D, Light as L};
        &[
            ([128, 128, 128], 0.5, [L, D, L, D]),
            ([242, 234, 228], 0.8, [L, L, L, L]),
            ([78, 58, 90], 0.8, [D, D, D, D]),
        ]
    };

    fn tint(
        dot: [u8; 3],
        opacity: f64,
        conditions: Conditions,
    ) -> Tint {
        Tint::of(&theme(&[dot], opacity), conditions)
    }

    fn painted(
        theme: &SpaceTheme,
        (conditions, under): (Conditions, [f64; 3]),
        at: [f64; 2],
    ) -> Rgb {
        let top = crate::gradient::fill(theme, conditions).sample(at, WINDOW);
        let lit = 1.0 - theme.texture().opacity() * 0.268;
        let shown = top.over(Rgba::new(under, 1.0)).channels();
        Rgb::rounded(shown.map(|channel| channel * lit))
    }

    fn nominal(conditions: Conditions) -> (Conditions, [f64; 3]) {
        match conditions.scheme() {
            Scheme::Light => (conditions, [220.0, 218.0, 214.0]),
            Scheme::Dark => (conditions, [44.0, 40.0, 38.0]),
        }
    }

    fn shown(
        text: Rgba,
        ground: Rgb,
    ) -> f64 {
        let over = text.over(Rgba::new(ground.exact(), 1.0));
        contrast_ratio(Rgb::rounded(over.channels()), ground)
    }

    fn hovered(
        chrome: Scheme,
        ground: Rgb,
    ) -> Rgb {
        let (shade, alpha) = match chrome {
            Scheme::Light => (0.0, 0.08),
            Scheme::Dark => (255.0, 0.12),
        };
        let wash = Rgba::new([shade; 3], alpha);
        Rgb::rounded(wash.over(Rgba::new(ground.exact(), 1.0)).channels())
    }

    fn colors() -> impl Iterator<Item = [u8; 3]> {
        SHADES.into_iter().flat_map(|red| {
            SHADES
                .into_iter()
                .flat_map(move |green| SHADES.into_iter().map(move |blue| [red, green, blue]))
        })
    }

    fn grained(
        dot: [u8; 3],
        opacity: f64,
    ) -> [SpaceTheme; 2] {
        [(0.0, -1.0), (-1.0, 0.0)].map(|(dx, dy)| {
            let mut grained = theme(&[dot], opacity);
            grained.texture_mut().turn_to(dx, dy);
            grained
        })
    }

    fn themes() -> impl Iterator<Item = SpaceTheme> {
        let strengths = colors().flat_map(|dot| OPACITIES.map(|opacity| (dot, opacity)));
        strengths.flat_map(|(dot, opacity)| grained(dot, opacity))
    }

    fn assert_readable(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) {
        let found = Tint::of(theme, conditions);
        let (ink, muted) = (found.ink().expect("ink"), found.muted().expect("muted"));
        let ground = painted(theme, nominal(conditions), [100.0, 500.0]);
        let washed = hovered(found.chrome(), ground);
        let ratios = [
            shown(ink, ground),
            shown(muted, ground),
            shown(ink, washed),
            shown(ink, found.solid()),
        ];
        let floors = [4.5, 3.0, 3.0, 4.5];
        let readable = ratios
            .iter()
            .zip(floors)
            .all(|(&ratio, floor)| ratio >= floor);
        assert!(readable, "{theme:?} {conditions:?}: {ratios:?}");
    }

    fn everywhere(
        themes: impl Iterator<Item = SpaceTheme>
    ) -> impl Iterator<Item = (SpaceTheme, Conditions)> {
        themes.flat_map(|theme| FOUR.map(|conditions| (theme.clone(), conditions)))
    }

    #[test]
    fn text_and_placeholder_stay_readable_on_what_is_painted() {
        for (theme, conditions) in everywhere(themes()) {
            assert_readable(&theme, conditions);
        }
    }

    fn on_any_desktop(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) -> [f64; 2] {
        let found = Tint::of(theme, conditions);
        let (ink, muted) = (found.ink().expect("ink"), found.muted().expect("muted"));
        let base = base_tint(conditions.scheme());
        let grounds = [0.0, 255.0].map(|desktop| {
            let under = base.over(Rgba::new([desktop; 3], 1.0)).channels();
            painted(theme, (conditions, under), [100.0, 500.0])
        });
        [ink, muted].map(|text| {
            let ratios = grounds.map(|ground| shown(text, ground));
            ratios[0].min(ratios[1])
        })
    }

    fn lower(
        [text, muted]: [f64; 2],
        [other_text, other_muted]: [f64; 2],
    ) -> [f64; 2] {
        [text.min(other_text), muted.min(other_muted)]
    }

    #[test]
    fn a_black_or_white_desktop_still_leaves_the_text_legible() {
        let see_through =
            themes().flat_map(|theme| [FOUR[0], FOUR[1]].map(|c| on_any_desktop(&theme, c)));
        let worst = see_through.fold([f64::MAX; 2], lower);
        assert!(worst[0] >= 2.8 && worst[1] >= 2.2, "{worst:?}");
    }

    fn where_text_is_drawn(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) -> [f64; 3] {
        let found = Tint::of(theme, conditions);
        let (ink, muted) = (found.ink().expect("ink"), found.muted().expect("muted"));
        let sidebar = [0.0, 130.0, 260.0]
            .into_iter()
            .flat_map(|x| [0.0, 300.0, 600.0, 900.0].map(|y| [x, y]));
        let first_tabs = [[390.0, 20.0], [520.0, 20.0]];
        let grounds: Vec<Rgb> = sidebar
            .chain(first_tabs)
            .map(|[x, y]| match conditions.sidebar() {
                SidebarSide::Left => [x, y],
                SidebarSide::Right => [WINDOW[0] - x, y],
            })
            .map(|at| painted(theme, nominal(conditions), at))
            .collect();
        let least = |ratio: &dyn Fn(Rgb) -> f64| {
            let ratios = grounds.iter().map(|&ground| ratio(ground));
            ratios.fold(f64::MAX, f64::min)
        };
        let poles =
            [0, 255].map(|shade| least(&|ground| contrast_ratio(Rgb::from([shade; 3]), ground)));
        [
            least(&|ground| shown(ink, ground)),
            least(&|ground| shown(muted, ground)),
            poles[0].max(poles[1]),
        ]
    }

    fn assert_as_readable_as_one_ink_can_be(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) {
        let [text, muted, best] = where_text_is_drawn(theme, conditions);
        assert!(
            text >= best.min(4.5) - 0.2 && muted >= best.min(3.0) - 0.2,
            "{theme:?} {conditions:?}: {text} {muted} of {best}"
        );
    }

    fn blended(
        preset: &Preset,
        opacity: f64,
    ) -> SpaceTheme {
        let mut theme = SpaceTheme::default();
        theme.field_mut().apply(preset);
        theme.set_opacity(opacity);
        theme
    }

    fn two_far_colours() -> SpaceTheme {
        let mut theme = SpaceTheme::default();
        theme.field_mut().place(Point::new(121.0, 84.0));
        theme.field_mut().add();
        theme.set_opacity(0.8);
        theme
    }

    #[test]
    fn a_blend_of_colours_reads_as_well_as_one_ink_can_make_it_beside_either_edge() {
        let presets = pages().iter().flatten();
        let themes = presets.flat_map(|preset| OPACITIES.map(|opacity| blended(preset, opacity)));
        let cases = everywhere(themes.chain([two_far_colours()])).flat_map(beside_either_edge);
        for (theme, conditions) in cases {
            assert_as_readable_as_one_ink_can_be(&theme, conditions);
        }
    }

    fn beside_either_edge(
        (theme, conditions): (SpaceTheme, Conditions)
    ) -> [(SpaceTheme, Conditions); 2] {
        [SidebarSide::Left, SidebarSide::Right]
            .map(|side| (theme.clone(), conditions.with_sidebar(side)))
    }

    #[test]
    fn a_blue_sidebar_under_a_yellow_far_corner_is_written_on_in_white() {
        let found = Tint::of(&two_far_colours(), FOUR[3]);
        assert_eq!(found.chrome(), Scheme::Dark, "{found:?}");
    }

    #[test]
    fn the_chrome_scheme_follows_what_is_painted() {
        for &(dot, opacity, expected) in CHROME {
            let found = FOUR.map(|conditions| tint(dot, opacity, conditions).chrome());
            assert_eq!(found, expected, "{dot:?}");
        }
    }

    #[test]
    fn a_mid_green_window_in_a_dark_app_gets_light_ink() {
        let green = theme(&[[80, 160, 110]], 0.65);
        let ground = painted(&green, nominal(FOUR[1]), [130.0, 450.0]);
        assert_eq!(ground, Rgb::new(63, 108, 78), "about rgb(70, 105, 80)");
        let found = Tint::of(&green, FOUR[1]);
        assert_eq!(found.chrome(), Scheme::Dark, "{found:?}");
        let ink = found.ink().expect("ink");
        assert!(shown(ink, ground) >= 4.5, "{found:?}");
    }

    fn apart(
        a: Rgb,
        b: Rgb,
    ) -> u8 {
        let pairs = a.channels().into_iter().zip(b.channels());
        pairs.map(|(a, b)| a.abs_diff(b)).max().unwrap_or(0)
    }

    #[test]
    fn the_flat_sidebar_fill_is_the_colour_behind_the_sidebar() {
        let presets = pages().iter().flatten();
        let themes = presets.map(|preset| blended(preset, 0.8));
        for (theme, conditions) in everywhere(themes) {
            let behind = painted(&theme, nominal(conditions), [130.0, 450.0]);
            let solid = Tint::of(&theme, conditions).solid();
            let off = apart(solid, behind);
            assert!(off <= 32, "{theme:?}: {solid:?} {behind:?}");
        }
    }

    #[test]
    fn a_pale_dot_painted_dark_gets_light_ink() {
        let found = tint([242, 234, 228], 0.3, FOUR[1]);
        let ink = found.ink().expect("ink");
        assert!(near(ink, [253.0, 252.0, 252.0], 0.9), "{found:?}");
        assert_eq!(found.accent(), Rgb::new(114, 111, 109), "{found:?}");
        assert!((found.pane_alpha() - 0.66).abs() < 0.0001, "{found:?}");
    }

    #[test]
    fn an_opaque_light_window_gets_dark_ink_over_its_own_fill() {
        let found = tint([96, 108, 56], 0.5, FOUR[2]);
        let ink = found.ink().expect("ink");
        assert_eq!(found.chrome(), Scheme::Light, "{found:?}");
        assert!(near(ink, [12.0, 13.0, 7.0], 0.9), "{found:?}");
        assert_eq!(found.solid(), Rgb::new(201, 205, 187), "{found:?}");
    }

    #[test]
    fn no_colour_keeps_the_scheme_and_a_moss_accent() {
        const CASES: [Rgb; 4] = [
            Rgb::new(240, 240, 244),
            Rgb::new(23, 23, 26),
            Rgb::new(240, 240, 244),
            Rgb::new(23, 23, 26),
        ];
        for (conditions, solid) in FOUR.into_iter().zip(CASES) {
            let found = Tint::of(&SpaceTheme::default(), conditions);
            let kept = (found.chrome(), found.ink(), found.solid(), found.accent());
            let moss = Rgb::new(96, 108, 56);
            assert_eq!(
                kept,
                (conditions.scheme(), None, solid, moss),
                "{conditions:?}"
            );
            let signal = Rgba::new([217.0, 164.0, 65.0], 1.0);
            assert!(found.legible_share(signal) <= 0.0, "{conditions:?}");
        }
    }
}
