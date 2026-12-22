use gpui::{
    App, FontId, Hsla, Pixels, Point, ShapedGlyph, ShapedLine, SharedString, TextAlign, TextStyle,
    Window, point, px,
};

use crate::foundation::design::tokens::text::tracking;

#[derive(Clone)]
pub(crate) struct TrackedLine {
    line: ShapedLine,
    spacing: Pixels,
    color: Hsla,
}

impl TrackedLine {
    pub(super) fn shape(
        text: SharedString,
        style: &TextStyle,
        em: f32,
        window: &Window,
    ) -> Self {
        let font_size = style.font_size.to_pixels(window.rem_size());
        let run = style.to_run(text.len());
        let line = window
            .text_system()
            .shape_line(text, font_size, &[run], None);
        Self {
            line,
            spacing: tracking::at(em, font_size),
            color: style.color,
        }
    }

    pub(super) fn extent(&self) -> (Pixels, Pixels) {
        (self.line.ascent, self.line.descent)
    }

    pub(crate) fn width(&self) -> Pixels {
        self.x_at(self.count())
    }

    pub(super) fn count(&self) -> usize {
        self.glyphs().count()
    }

    pub(super) fn x_at(
        &self,
        index: usize,
    ) -> Pixels {
        let shaped = self
            .glyphs()
            .nth(index)
            .map_or(self.line.width, |(_, glyph)| glyph.position.x);
        shaped + self.spacing * glyphs_before(index)
    }

    pub(super) fn kept_within(
        &self,
        room: Pixels,
    ) -> usize {
        (0..self.count())
            .take_while(|index| self.x_at(index + 1) - self.spacing <= room)
            .count()
    }

    pub(super) fn paint(
        &self,
        count: usize,
        origin: Point<Pixels>,
        window: &mut Window,
    ) {
        for (index, placed) in self.glyphs().take(count).enumerate() {
            let x = origin.x + placed.1.position.x + self.spacing * glyphs_before(index);
            let at = point(x, origin.y + placed.1.position.y);
            log_failure(self.paint_glyph(at, placed, window));
        }
    }

    pub(crate) fn of(
        line: ShapedLine,
        spacing: Pixels,
        color: Hsla,
    ) -> Self {
        Self {
            line,
            spacing,
            color,
        }
    }

    fn glyphs(&self) -> impl Iterator<Item = (FontId, &ShapedGlyph)> {
        self.line
            .runs
            .iter()
            .flat_map(|run| run.glyphs.iter().map(move |glyph| (run.font_id, glyph)))
    }

    fn paint_glyph(
        &self,
        at: Point<Pixels>,
        placed: (FontId, &ShapedGlyph),
        window: &mut Window,
    ) -> gpui::Result<()> {
        let (font_id, glyph) = placed;
        if glyph.is_emoji {
            return window.paint_emoji(at, font_id, glyph.id, self.line.font_size);
        }
        window.paint_glyph(at, font_id, glyph.id, self.line.font_size, self.color)
    }
}

fn glyphs_before(index: usize) -> f32 {
    u16::try_from(index).map_or(f32::from(u16::MAX), f32::from)
}

fn log_failure(painted: gpui::Result<()>) {
    if let Err(error) = painted {
        tracing::warn!(%error, "painting a tracked glyph failed");
    }
}

impl TrackedLine {
    pub(crate) fn x_for_index(
        &self,
        index: usize,
    ) -> Pixels {
        let before = self.glyphs().filter(|(_, glyph)| glyph.index < index);
        self.line.x_for_index(index) + self.spacing * glyphs_before(before.count())
    }

    pub(crate) fn closest_index_for_x(
        &self,
        x: Pixels,
    ) -> usize {
        let distance = |index: usize| f32::from(self.x_for_index(index) - x).abs();
        let starts = self.glyphs().map(|(_, glyph)| glyph.index);
        starts
            .chain([self.line.len])
            .min_by(|a, b| distance(*a).total_cmp(&distance(*b)))
            .unwrap_or_default()
    }

    pub(crate) fn index_for_x(
        &self,
        x: Pixels,
    ) -> Option<usize> {
        if x < px(0.0) || x >= self.width() {
            return None;
        }
        let starts = self.glyphs().map(|(_, glyph)| glyph.index);
        starts
            .take_while(|index| self.x_for_index(*index) <= x)
            .last()
    }

    pub(crate) fn paint_line(
        &self,
        origin: Point<Pixels>,
        window: &mut Window,
        cx: &mut App,
    ) -> gpui::Result<()> {
        let line_height = window.line_height();
        if self.spacing == px(0.0) {
            return self
                .line
                .paint(origin, line_height, TextAlign::Left, None, window, cx);
        }
        let (ascent, descent) = self.extent();
        let padding = (line_height - ascent - descent) / 2.0;
        let baseline = point(origin.x, origin.y + padding + ascent);
        self.paint(self.count(), baseline, window);
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, TextStyle, div, px};

    use super::*;
    use crate::testing::test_support::probe::open;

    const SAMPLE: &str = "Crowbar";
    const SIZE: f32 = 20.0;
    const EM: f32 = 0.1;
    const ROOM_CASES: [f32; 5] = [0.0, 13.0, 40.0, 75.0, 400.0];

    fn kept_and_bounds(
        room: Pixels,
        window: &Window,
    ) -> (usize, Pixels, Pixels) {
        let style = TextStyle {
            font_size: px(SIZE).into(),
            ..window.text_style()
        };
        let line = TrackedLine::shape(SAMPLE.into(), &style, EM, window);
        let kept = line.kept_within(room);
        let next = (kept < line.count()).then(|| line.x_at(kept + 1) - line.spacing);
        (
            kept,
            line.x_at(kept) - line.spacing,
            next.unwrap_or(Pixels::MAX),
        )
    }

    #[gpui::test]
    fn a_line_keeps_the_glyphs_that_end_within_its_room(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| div());
        for room in ROOM_CASES.map(px) {
            let (kept, last_end, next_end) = cx.update(|window, _| kept_and_bounds(room, window));
            assert!(
                (kept == 0 || last_end <= room) && next_end > room,
                "{room:?}: {kept} kept, ending at {last_end:?}, the next at {next_end:?}"
            );
        }
    }

    #[gpui::test]
    fn each_boundary_sits_after_the_spacing_of_the_glyphs_before_it(cx: &mut TestAppContext) {
        let cx = cx.add_empty_window();
        let (spaced, plain) = cx.update(|window, _| {
            let style = TextStyle::default();
            let shape = |em| TrackedLine::shape("Name".into(), &style, em, window);
            (shape(0.1), shape(0.0))
        });
        let spacing = spaced.x_for_index(2) - plain.x_for_index(2);
        assert!(spacing > px(0.0), "two glyphs are spaced");
        assert_eq!(spaced.closest_index_for_x(spaced.x_for_index(3)), 3);
        assert_eq!(spaced.index_for_x(spaced.x_for_index(1)), Some(1));
        assert_eq!(spaced.index_for_x(spaced.width()), None);
    }
}
