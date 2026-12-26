use std::time::Instant;

use gpui::{
    App, Bounds, Element, ElementId, FontId, GlobalElementId, InspectorElementId, LayoutId, Pixels,
    Point, ShapedGlyph, ShapedLine, Style, Window, point, px,
};

use crate::view::motion::letter_pose::letter_pose;
use crate::view::motion::step_motion::StepMotion;

const TRACKING_EM: f32 = -0.01;

pub(crate) struct LetterRise {
    text: &'static str,
    first: usize,
    clock: (StepMotion, Instant),
}

impl LetterRise {
    pub(crate) fn new(
        text: &'static str,
        first: usize,
        clock: (StepMotion, Instant),
    ) -> Self {
        Self { text, first, clock }
    }

    fn paint_letter(
        &self,
        placed: (FontId, &ShapedGlyph),
        at: (Point<Pixels>, Pixels),
        window: &mut Window,
    ) {
        let ((font, glyph), (origin, size)) = (placed, at);
        let ink = window.text_style().color;
        let (motion, now) = self.clock;
        let index = self.first + glyph.index;
        let rising = (index + 1, |elapsed| letter_pose(index, elapsed));
        let pose = motion.welcome(rising, now);
        let at = point(origin.x, origin.y + px(pose.offset_y));
        let painted = window.paint_glyph(at, font, glyph.id, size, ink.opacity(pose.alpha));
        if let Err(error) = painted {
            tracing::warn!(%error, "painting a heading letter failed");
        }
    }
}

fn glyphs(line: &ShapedLine) -> impl Iterator<Item = (FontId, &ShapedGlyph)> {
    line.runs
        .iter()
        .flat_map(|run| run.glyphs.iter().map(move |glyph| (run.font_id, glyph)))
}

fn tracked(
    line: &ShapedLine,
    glyphs_before: usize,
) -> Pixels {
    let count = u16::try_from(glyphs_before).map_or(f32::from(u16::MAX), f32::from);
    line.font_size * TRACKING_EM * count
}

impl Element for LetterRise {
    type RequestLayoutState = ShapedLine;
    type PrepaintState = ();

    fn id(&self) -> Option<ElementId> {
        None
    }

    fn source_location(&self) -> Option<&'static core::panic::Location<'static>> {
        None
    }

    fn request_layout(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        window: &mut Window,
        cx: &mut App,
    ) -> (LayoutId, ShapedLine) {
        let style = window.text_style();
        let size = style.font_size.to_pixels(window.rem_size());
        let run = style.to_run(self.text.len());
        let line = window
            .text_system()
            .shape_line(self.text.into(), size, &[run], None);
        let mut room = Style {
            flex_shrink: 0.0,
            ..Style::default()
        };
        room.size.width = (line.width + tracked(&line, glyphs(&line).count())).into();
        room.size.height = style.line_height_in_pixels(window.rem_size()).into();
        (window.request_layout(room, [], cx), line)
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        _: &mut ShapedLine,
        _: &mut Window,
        _: &mut App,
    ) {
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        line: &mut ShapedLine,
        (): &mut (),
        window: &mut Window,
        _: &mut App,
    ) {
        let style = window.text_style();
        let height = style.line_height_in_pixels(window.rem_size());
        let baseline = bounds.top() + (height - line.ascent - line.descent) / 2.0 + line.ascent;
        for (before, (font, glyph)) in glyphs(line).enumerate() {
            let x = bounds.left() + glyph.position.x + tracked(line, before);
            let origin = point(x, baseline + glyph.position.y);
            self.paint_letter((font, glyph), (origin, line.font_size), window);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use gpui::{
        InteractiveElement as _, ParentElement as _, Styled as _, TestAppContext, div, px, size,
    };

    use super::*;

    #[gpui::test]
    fn a_rising_line_takes_the_room_of_its_text(cx: &mut TestAppContext) {
        let cx = cx.add_empty_window();
        let clock = (StepMotion::Still, Instant::now());
        cx.draw(
            point(px(0.0), px(0.0)),
            size(px(900.0), px(200.0)),
            |_, _| {
                let line = LetterRise::new("abc", 0, clock);
                let held = div().debug_selector(|| "line".into()).child(line);
                div()
                    .flex()
                    .text_size(px(64.0))
                    .line_height(px(70.0))
                    .child(held)
            },
        );
        let bounds = cx.debug_bounds("line").expect("the line");
        assert_eq!(bounds.size.height, px(70.0));
        assert!(bounds.size.width > px(0.0) && bounds.size.width < px(900.0));
    }
}
