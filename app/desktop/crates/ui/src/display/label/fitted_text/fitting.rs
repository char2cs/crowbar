use std::slice;

use gpui::{SharedString, TextRun, TextStyle, TruncateFrom, Window, px};

use crate::display::label::fitted_text::fitted::Fitted;
use crate::display::label::fitted_text::pieces::pieces;

const STEPS: u8 = 16;
const MOST_LINES: u8 = 8;
const SLACK: f32 = 1.0;
const ELLIPSIS: &str = "\u{2026}";

#[derive(Debug)]
pub(super) struct Fitting {
    text: SharedString,
    run: TextRun,
    letters: (f32, f32),
    most: (f32, f32),
}

impl Fitting {
    pub(super) fn new(
        text: SharedString,
        style: &TextStyle,
        [letters, most]: [(f32, f32); 2],
    ) -> Self {
        Self {
            run: style.to_run(text.len()),
            text,
            letters,
            most,
        }
    }

    pub(super) fn within(
        &self,
        room: f32,
        window: &Window,
    ) -> Fitted {
        let widest = self.widest_piece(window) + SLACK;
        let shares = (0..=STEPS).map(|step| {
            let down = f32::from(step) / f32::from(STEPS);
            down.mul_add(self.most.1 - 1.0, 1.0)
        });
        let mut whole = shares.filter(|share| widest * share <= room);
        let fitted = whole.find_map(|share| {
            let fitted = self.at(share, (self.text.clone(), room), window);
            (fitted.size().1 <= self.most.0).then_some(fitted)
        });
        fitted.unwrap_or_else(|| self.cut(room, window))
    }

    fn at(
        &self,
        share: f32,
        (text, room): (SharedString, f32),
        window: &Window,
    ) -> Fitted {
        let (size, line) = (self.letters.0 * share, self.letters.1 * share);
        let run = self.run_over(text.len());
        let system = window.text_system();
        let shaped = system.shape_text(text, px(size), &[run], Some(px(room)), None);
        if let Err(error) = &shaped {
            tracing::warn!(%error, "a text could not be fitted");
        }
        let lines = shaped.into_iter().flatten().collect();
        Fitted { lines, line }
    }

    fn cut(
        &self,
        room: f32,
        window: &Window,
    ) -> Fitted {
        let (size, line) = self.letters;
        let fits = |count: &u8| line * self.most.1 * f32::from(*count) <= self.most.0;
        let count = (1..=MOST_LINES).take_while(fits).last().unwrap_or(1);
        let system = window.text_system();
        let mut wrapper = system.line_wrapper(self.run.font.clone(), px(size * self.most.1));
        let (text, _) = wrapper.truncate_wrapped_line(
            self.text.clone(),
            px(room),
            usize::from(count),
            ELLIPSIS,
            slice::from_ref(&self.run),
            TruncateFrom::End,
        );
        self.at(self.most.1, (text, room), window)
    }

    fn run_over(
        &self,
        len: usize,
    ) -> TextRun {
        TextRun {
            len,
            ..self.run.clone()
        }
    }

    fn widest_piece(
        &self,
        window: &Window,
    ) -> f32 {
        let pieces = pieces(&self.text).into_iter().map(str::trim_end);
        let widths = pieces.map(|piece| {
            let run = self.run_over(piece.len());
            let (piece, size) = (SharedString::from(piece.to_owned()), px(self.letters.0));
            let line = window.text_system().shape_line(piece, size, &[run], None);
            f32::from(line.width)
        });
        widths.fold(0.0, f32::max)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, TextStyle};

    use super::*;

    const NAME: &str = "Round the prices of the harbour shop to cents";

    fn fitted(
        cx: &mut TestAppContext,
        (room, height): (f32, f32),
    ) -> Fitted {
        let window = cx.add_empty_window();
        window.update(|window, _| {
            let boxed = [(40.0, 44.0), (height, 0.3)];
            let fitting = Fitting::new(NAME.into(), &TextStyle::default(), boxed);
            fitting.within(room, window)
        })
    }

    #[gpui::test]
    fn letters_shrink_only_as_far_as_the_box_asks_and_are_cut_last(cx: &mut TestAppContext) {
        let cases = [
            ((2000.0, 44.0), true, true),
            ((400.0, 400.0), true, true),
            ((400.0, 90.0), false, true),
            ((60.0, 20.0), false, false),
        ];
        for ((room, height), is_whole_size, is_whole_text) in cases {
            let fitted = fitted(cx, (room, height));
            let text: String = fitted.lines.iter().map(|line| line.text.as_str()).collect();
            assert!((fitted.line < 44.0) != is_whole_size, "{room} {height}");
            assert_eq!(text == NAME, is_whole_text, "{room} {height}: {text}");
            assert!(fitted.size().1 <= height, "{room} {height}");
        }
    }
}
