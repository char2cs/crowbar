use std::rc::Rc;

use gpui::{Font, SharedString, TextRun, Window, WindowTextSystem, px};

type Letters = (f32, f32);

pub(crate) struct Fitting {
    system: Rc<WindowTextSystem>,
    pub(crate) scale: f32,
}

impl Fitting {
    pub(crate) fn of(
        window: &Window,
        scale: f32,
    ) -> Self {
        let system = Rc::clone(window.text_system());
        Self { system, scale }
    }

    pub(crate) fn fitted<'a>(
        &self,
        words: impl IntoIterator<Item = &'a str>,
        letters: (&Font, Letters),
        room: f32,
    ) -> Letters {
        let (font, (size, line)) = letters;
        if self.scale <= 1.0 {
            return (size * self.scale, line * self.scale);
        }
        let widths = words.into_iter().map(|word| self.width(word, font, size));
        let widest = widths.fold(1.0, f32::max);
        let share = (room / widest).clamp(1.0, self.scale);
        (size * share, line * share)
    }

    pub(crate) fn width(
        &self,
        text: &str,
        font: &Font,
        size: f32,
    ) -> f32 {
        let (text, run) = shaped(text, font);
        let line = self.system.shape_line(text, px(size), &[run], None);
        line.width.into()
    }

    pub(crate) fn lines(
        &self,
        text: &str,
        (font, size): (&Font, f32),
        room: f32,
    ) -> usize {
        let (text, run) = shaped(text, font);
        let room = Some(px(room));
        let shaped = self.system.shape_text(text, px(size), &[run], room, None);
        let lines = |line: &gpui::WrappedLine| line.wrap_boundaries().len() + 1;
        shaped.map_or(1, |shaped| shaped.iter().map(lines).sum())
    }
}

fn shaped(
    text: &str,
    font: &Font,
) -> (SharedString, TextRun) {
    let run = TextRun {
        len: text.len(),
        font: font.clone(),
        color: gpui::black(),
        background_color: None,
        underline: None,
        strikethrough: None,
    };
    (SharedString::from(text.to_owned()), run)
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, font};

    use super::*;

    #[gpui::test]
    fn letters_grow_until_the_widest_word_fills_the_room(cx: &mut TestAppContext) {
        const CASES: [(f32, f32, f32); 4] = [
            (1.0, 10.0, 20.0),
            (0.5, 10.0, 10.0),
            (3.0, 5000.0, 60.0),
            (3.0, 10.0, 20.0),
        ];
        let window = cx.add_empty_window();
        let letters = (&font("Inter"), (20.0, 24.0));
        for (scale, room, wanted) in CASES {
            let fitting = window.update(|window, _| Fitting::of(window, scale));
            let (size, _) = fitting.fitted(["Connect", "it"], letters, room);
            assert!((size - wanted).abs() < 0.01, "{scale} in {room}: {size}");
        }
        let fitting = window.update(|window, _| Fitting::of(window, 3.0));
        let room = fitting.width("Connect", letters.0, 40.0);
        let (size, _) = fitting.fitted(["Connect", "it"], letters, room);
        assert!((size - 40.0).abs() < 0.5, "between: {size}");
    }
}
