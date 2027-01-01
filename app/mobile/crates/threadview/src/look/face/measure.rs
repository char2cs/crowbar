use gpui::{Font, Pixels, SharedString, TextRun, font, px};

use crate::look::along::along;
use crate::look::{Look, PLAIN_REM};

const ACCESSIBILITY: f32 = 28.0 / 17.0 - 0.01;

impl Look {
    pub(crate) fn is_huge(&self) -> bool {
        self.scale >= ACCESSIBILITY
    }

    pub(crate) fn lines(
        &self,
        text: &str,
        measure: (f32, f32),
    ) -> f32 {
        self.lines_of(text, font(self.text), measure)
    }

    pub(crate) fn lines_of(
        &self,
        text: &str,
        font: Font,
        (size, room): (f32, f32),
    ) -> f32 {
        let run = self.run(text, font);
        let text = SharedString::from(text.to_owned());
        let shaped = self
            .letters
            .shape_text(text, self.pixels(size), &[run], Some(px(room)), None);
        let counted = shaped.map(|shaped| {
            let lines = shaped.iter().map(|line| line.wrap_boundaries().len() + 1);
            along(lines.sum())
        });
        counted.unwrap_or_else(|error| {
            tracing::warn!(%error, "a text could not be measured");
            1.0
        })
    }

    pub(crate) fn width(
        &self,
        text: &str,
        font: Font,
        size: f32,
    ) -> f32 {
        let run = self.run(text, font);
        let text = SharedString::from(text.to_owned());
        let line = self
            .letters
            .shape_line(text, self.pixels(size), &[run], None);
        line.width().into()
    }

    fn pixels(
        &self,
        size: f32,
    ) -> Pixels {
        Self::size(size).to_pixels(px(PLAIN_REM * self.scale))
    }

    fn run(
        &self,
        text: &str,
        font: Font,
    ) -> TextRun {
        TextRun {
            len: text.len(),
            font,
            color: self.quiet(),
            background_color: None,
            underline: None,
            strikethrough: None,
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use gpui::TestAppContext;
    use ui::{Motion, Rotation};

    use super::*;
    use crate::look::turns::Turns;

    const LONG: &str = "Open the gate of the old lighthouse by the harbour";

    #[gpui::test]
    fn only_the_accessibility_sizes_are_huge_and_long_words_take_lines(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let cx = cx.add_empty_window();
        let cases = [(1.0, false), (23.0 / 17.0, false), (28.0 / 17.0, true)];
        for (scale, is_huge) in cases {
            cx.update(|window, _| window.set_rem_size(px(PLAIN_REM * scale)));
            let now = Instant::now();
            let turns = Turns::new(Rotation::new(now), now, Motion::default());
            let look = cx.update(|window, cx| Look::of(window, cx, turns));
            assert_eq!(look.is_huge(), is_huge, "{scale}");
            assert!(look.lines(LONG, (17.0, 100.0)) > 1.0);
            assert!(look.width(LONG, font(look.text), 17.0) > 100.0);
        }
    }
}
