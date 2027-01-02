use crate::foundation::design::theme::Theme;
use crate::foundation::design::theme::palette::Palette;
use crate::foundation::design::theme::tint::color_mix::mix;

const MUTED_TOWARD_INK: f32 = 0.88;
const BORDER_TOWARD_INK: f32 = 0.45;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum Contrast {
    #[default]
    Usual,
    Increased,
}

impl Theme {
    pub fn contrast(&self) -> Contrast {
        self.contrast
    }

    #[must_use]
    pub fn with_contrast(
        self,
        contrast: Contrast,
    ) -> Self {
        Self { contrast, ..self }
    }
}

impl Contrast {
    pub(crate) fn of(
        self,
        worn: &Palette,
    ) -> Palette {
        if self == Self::Usual {
            return *worn;
        }
        let toward = |share| mix(worn.background(), worn.foreground(), share).into();
        let (muted, border) = (toward(MUTED_TOWARD_INK), toward(BORDER_TOWARD_INK));
        Palette {
            muted_foreground: muted,
            control_muted_foreground: muted,
            border,
            input: border,
            sidebar_border: border,
            ..*worn
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Hsla, Rgba, rgb};

    use super::*;
    use crate::foundation::{Appearance, SpaceTint, Surface, ThemeMode};

    fn apart(
        color: Hsla,
        ground: Hsla,
    ) -> f32 {
        let (color, ground) = (Rgba::from(ground.blend(color)), Rgba::from(ground));
        (color.g - ground.g).abs()
    }

    #[test]
    fn muted_words_and_borders_step_toward_the_ink_on_every_surface() {
        let tint = SpaceTint::of(rgb(0x0033_6699), Appearance::Dark);
        let themes = [ThemeMode::Light, ThemeMode::Dark].map(|mode| {
            let plain = Theme::default().with_mode(mode);
            [plain, plain.with_tint(tint)]
        });
        let surfaces = [Surface::Window, Surface::Chrome];
        let worn = themes.as_flattened().iter();
        for (theme, surface) in worn.flat_map(|theme| surfaces.map(|surface| (theme, surface))) {
            let usual = theme.palette(surface);
            let strong = theme.with_contrast(Contrast::Increased).palette(surface);
            let ground = theme.palette(Surface::Window).background();
            let whole = apart(usual.foreground(), ground);
            let share = |color| apart(color, ground) / whole;
            let muted = share(strong.muted_foreground());
            let border = share(strong.border());
            assert!((muted - 0.88).abs() < 0.02, "{surface:?}: {muted}");
            assert!((border - 0.45).abs() < 0.02, "{surface:?}: {border}");
            assert_eq!(strong.foreground(), usual.foreground());
            assert_eq!(theme.with_contrast(Contrast::Usual).palette(surface), usual);
        }
    }
}
