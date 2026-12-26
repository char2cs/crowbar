use gpui::{Hsla, rgb, rgba};
use ui::Palette;

const FAILED: u32 = 0x00c4_302b;
const FAILED_WASH: u32 = 0xc430_2b38;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Tone {
    Ink,
    Accent,
    Mark,
    Wash,
}

pub(crate) fn failed_ink() -> Hsla {
    rgb(FAILED).into()
}

impl Tone {
    pub(crate) fn color(
        self,
        palette: &Palette,
    ) -> Hsla {
        match self {
            Self::Ink => palette.foreground(),
            Self::Accent => palette.pane_accent(),
            Self::Mark => failed_ink(),
            Self::Wash => rgba(FAILED_WASH).into(),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::{Surface, Theme};

    use super::*;

    #[gpui::test]
    fn the_failure_tones_are_one_red_at_two_strengths(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let palette = cx.update(|cx| Theme::app(cx).palette(Surface::Window));
        let (mark, wash) = (Tone::Mark.color(&palette), Tone::Wash.color(&palette));
        assert_eq!(mark, failed_ink());
        assert!((wash.a - 0.22).abs() < 0.005, "{}", wash.a);
        assert!((wash.h - mark.h).abs() < f32::EPSILON);
        assert_eq!(Tone::Ink.color(&palette), palette.foreground());
        assert_eq!(Tone::Accent.color(&palette), palette.primary());
    }
}
