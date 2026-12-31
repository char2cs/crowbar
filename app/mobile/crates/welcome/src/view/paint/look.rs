use backdrop::{conditions_of, solved};
use gpui::{Hsla, Rgba};
use gradient::SpaceTheme;
use ui::{Appearance, Palette, Surface, Theme, Wordmark};

const BRIGHT: f32 = 0.45;
const ON_PAPER: f32 = 0.68;
const ON_COLORS: f32 = 0.74;
const SOFT: f32 = 0.06;
const SOFTER: f32 = 0.1;

#[derive(Debug, Clone)]
pub(crate) struct Look {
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
        let ink = tinted.ink();
        let palette = tinted.palette(Surface::Window);
        let moss = Wordmark::moss(Appearance::Light);
        let (accent, on_accent, quiet) = match space.color_count() {
            0 => (moss, gpui::white(), ON_PAPER),
            _ => (palette.primary(), palette.primary_foreground(), ON_COLORS),
        };
        Self {
            text: theme.ui_family(),
            heading: theme.heading_family(),
            mono: theme.mono_family(),
            ink,
            quiet: ink.opacity(quiet),
            accent,
            on_accent,
            bright: brightened(moss, theme.appearance()),
            mark: Wordmark::moss(theme.appearance()),
            palette,
        }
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
    use super::*;

    #[test]
    fn moss_is_light_enough_to_be_seen_in_the_dark() {
        let moss = Wordmark::moss(Appearance::Light);
        assert_eq!(brightened(moss, Appearance::Light), moss);
        assert!(brightened(moss, Appearance::Dark).l > moss.l);
    }

    #[test]
    fn a_space_without_colors_is_paper_and_keeps_the_moss() {
        let paper = Look::of(Theme::default(), &SpaceTheme::default());
        assert_eq!(paper.accent, Wordmark::moss(Appearance::Light));
        assert_eq!(paper.on_accent, gpui::white());
    }
}
