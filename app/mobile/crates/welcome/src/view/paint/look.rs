use backdrop::{conditions_of, solved};
use gpui::{Hsla, Rgba};
use gradient::SpaceTheme;
use ui::{Appearance, Contrast, Palette, Surface, Theme, Wordmark};

const BRIGHT: f32 = 0.45;
const ON_COLORS: f32 = 0.74;
const LARGE: f32 = 1.6;
const SOFT: f32 = 0.06;
const SOFTER: f32 = 0.1;

#[derive(Debug, Clone)]
pub(crate) struct Look {
    pub(crate) scale: f32,
    pub(crate) palette: Palette,
    pub(crate) text: &'static str,
    pub(crate) heading: &'static str,
    pub(crate) mono: &'static str,
    pub(crate) ink: Hsla,
    pub(crate) quiet: Hsla,
    pub(crate) accent: Hsla,
    pub(crate) on_accent: Hsla,
    pub(crate) bright: Hsla,
    pub(crate) mark: Hsla,
}

impl Look {
    pub(crate) fn of(
        theme: Theme,
        space: &SpaceTheme,
    ) -> Self {
        let tinted = theme.with_tint(solved(space, conditions_of(&theme)));
        let palette = tinted.palette(Surface::Window);
        let chrome = tinted.palette(Surface::Chrome);
        let colored = chrome.foreground();
        let moss = Wordmark::moss(Appearance::Light);
        let (ink, quiet) = match space.color_count() {
            0 => (palette.foreground(), palette.muted_foreground()),
            _ if theme.contrast() == Contrast::Increased => (colored, chrome.muted_foreground()),
            _ => (colored, colored.opacity(ON_COLORS)),
        };
        let (accent, on_accent) = match space.color_count() {
            0 => (moss, gpui::white()),
            _ => (palette.primary(), palette.primary_foreground()),
        };
        Self {
            scale: theme.ui_scale(),
            text: theme.ui_family(),
            heading: theme.heading_family(),
            mono: theme.mono_family(),
            ink,
            quiet,
            accent,
            on_accent,
            bright: brightened(moss, theme.appearance()),
            mark: Wordmark::moss(theme.appearance()),
            palette,
        }
    }

    pub(crate) fn is_grown(&self) -> bool {
        self.scale > 1.0
    }

    pub(crate) fn is_large(&self) -> bool {
        self.scale > LARGE
    }

    pub(crate) fn soft(&self) -> Hsla {
        self.ink.opacity(SOFT)
    }

    pub(crate) fn softer(&self) -> Hsla {
        self.ink.opacity(SOFTER)
    }
}

fn brightened(
    color: Hsla,
    appearance: Appearance,
) -> Hsla {
    if appearance == Appearance::Light {
        return color;
    }
    whitened(color, BRIGHT)
}

pub(crate) fn whitened(
    color: Hsla,
    share: f32,
) -> Hsla {
    let color = Rgba::from(color);
    let lit = |channel: f32| channel.mul_add(share, 1.0 - share);
    Hsla::from(Rgba {
        r: lit(color.r),
        g: lit(color.g),
        b: lit(color.b),
        a: color.a,
    })
}

#[cfg(test)]
mod tests {
    use gradient::{Point, Tint};
    use ui::ThemeMode;
    use ui::testing::contrast_ratio;

    use super::*;

    const READS: f32 = 4.5;
    const STRONG: f64 = 0.8;
    const CASES: [ThemeMode; 2] = [ThemeMode::Light, ThemeMode::Dark];

    #[test]
    fn what_is_written_reads_on_the_colors_of_every_space() {
        let presets = gradient::pages().iter().flatten();
        let plain = presets.filter(|preset| preset.swatch().len() == 1);
        for (preset, mode) in plain.flat_map(|it| CASES.map(|mode| (it, mode))) {
            let theme = Theme::default().with_mode(mode);
            let mut space = SpaceTheme::default();
            space.field_mut().apply(preset);
            space.set_opacity(STRONG);
            let ground = Tint::of(&space, conditions_of(&theme)).solid().channels();
            let [r, g, b] = ground.map(|channel| f32::from(channel) / 255.0);
            let ground = Rgba { r, g, b, a: 1.0 };
            let ratio = contrast_ratio(Look::of(theme, &space).ink, ground.into());
            assert!(ratio >= READS, "{mode:?} {preset:?}: {ratio}");
        }
    }

    #[test]
    fn moss_is_light_enough_to_be_seen_in_the_dark() {
        let moss = Wordmark::moss(Appearance::Light);
        assert_eq!(brightened(moss, Appearance::Light), moss);
        assert!(brightened(moss, Appearance::Dark).l > moss.l);
    }

    #[test]
    fn with_more_contrast_the_quiet_words_come_closer_to_the_ink() {
        let mut colors = SpaceTheme::default();
        colors.field_mut().place(Point::new(179.0, 233.0));
        for (mode, space) in CASES.iter().zip([SpaceTheme::default(), colors]) {
            let usual = Theme::default().with_mode(*mode);
            let strong = usual.with_contrast(Contrast::Increased);
            let [usual, strong] = [usual, strong].map(|theme| Look::of(theme, &space));
            assert_ne!(strong.quiet, usual.quiet, "{mode:?}");
            assert_eq!(strong.ink, usual.ink, "{mode:?}");
        }
    }

    fn plain(mode: ThemeMode) -> Look {
        Look::of(Theme::default().with_mode(mode), &SpaceTheme::default())
    }

    #[test]
    fn a_space_without_colors_is_written_like_the_pages_and_keeps_the_moss() {
        for mode in CASES {
            let look = plain(mode);
            assert_eq!(look.ink, look.palette.foreground(), "{mode:?}");
            assert_eq!(look.accent, Wordmark::moss(Appearance::Light), "{mode:?}");
        }
    }

    #[test]
    fn everything_can_be_read_on_the_plain_page() {
        const SEEN: f32 = 2.5;
        for look in CASES.map(plain) {
            let page = look.palette.pane_chrome_bg();
            let written = [(look.ink, page), (look.quiet, page)];
            let written = [written, [(look.on_accent, look.accent); 2]];
            let written = written.as_flattened().iter();
            let mut ratios = written.map(|(color, ground)| contrast_ratio(*color, *ground));
            assert!(ratios.all(|ratio| ratio >= READS), "{page:?}");
            let button = contrast_ratio(look.accent, page);
            assert!(button >= SEEN, "{page:?}: {button}");
        }
    }
}
