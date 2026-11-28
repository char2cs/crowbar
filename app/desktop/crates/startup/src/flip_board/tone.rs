use gpui::Hsla;
use ui::Palette;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Tone {
    Ink,
    Accent,
}

impl Tone {
    pub(crate) fn color(
        self,
        palette: &Palette,
    ) -> Hsla {
        match self {
            Self::Ink => palette.foreground(),
            Self::Accent => palette.primary(),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::{Surface, Theme};

    use super::*;

    #[gpui::test]
    fn done_dots_are_ink_and_the_running_ones_accent(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("the design system installs"));
        let palette = cx.update(|cx| Theme::of(cx).palette(Surface::Window));
        assert_eq!(Tone::Ink.color(&palette), palette.foreground());
        assert_eq!(Tone::Accent.color(&palette), palette.primary());
    }
}
