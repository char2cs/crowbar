use gpui::{
    Div, Font, HighlightStyle, InteractiveElement, ParentElement, Styled, StyledText, div, font,
};
use slotview::Segment;

use crate::look::Look;
use crate::look::face::{DETAIL, DETAIL_LINE, Face, MONO_DETAIL};

const GAP: f32 = 5.0;

impl Face<'_> {
    pub(super) fn detail(
        &self,
        look: &Look,
        room: f32,
    ) -> Option<Div> {
        let id = self.row.id.as_str().to_owned();
        let line = div()
            .debug_selector(move || format!("detail {id}"))
            .text_size(Look::size(DETAIL))
            .line_height(look.points(DETAIL_LINE))
            .text_color(look.quiet());
        if let Some(sentence) = self.sentence() {
            return Some(said(line, look).child(sentence));
        }
        let subtitle = &self.row.subtitle;
        if self.place.is_none() && subtitle.is_empty() {
            return None;
        }
        let line = line
            .text_size(Look::size(MONO_DETAIL))
            .font_family(look.mono);
        if look.is_huge() {
            return Some(self.stacked_detail(line, look, room));
        }
        let place = self
            .place
            .map(|place| div().truncate().child(place.to_owned()));
        let drawn = |at| parts(subtitle.line(at).unwrap_or_default(), look);
        let height = look.points(DETAIL_LINE);
        let turning = look.turns.drawn(subtitle, height, drawn);
        let line = line.flex().gap(look.points(GAP));
        let line = line.overflow_hidden().whitespace_nowrap();
        Some(line.children(place).child(turning))
    }

    fn stacked_detail(
        &self,
        line: Div,
        look: &Look,
        room: f32,
    ) -> Div {
        let place = self.place.map(|place| div().child(place.to_owned()));
        let line = line.children(place);
        let subtitle = &self.row.subtitle;
        if subtitle.is_empty() {
            return line;
        }
        let drawn = |at| {
            let segments = subtitle.line(at).unwrap_or_default();
            div().w_full().child(flowing(segments, look))
        };
        let height = look.points(DETAIL_LINE * self.subtitle_lines(look, room));
        let turning = look.turns.drawn(subtitle, height, drawn);
        line.child(div().flex().child(turning))
    }

    pub(super) fn detail_lines(
        &self,
        look: &Look,
        room: f32,
    ) -> f32 {
        if let Some(sentence) = self.sentence() {
            return look.lines(&sentence, (DETAIL, room));
        }
        let mono = (font(look.mono), (MONO_DETAIL, room));
        let place = self.place.map(|place| look.lines_of(place, mono.0, mono.1));
        place.unwrap_or_default() + self.subtitle_lines(look, room)
    }

    fn subtitle_lines(
        &self,
        look: &Look,
        room: f32,
    ) -> f32 {
        let mono = || font(look.mono);
        let lines = self.subtitle_texts().into_iter();
        let lines = lines.map(|text| look.lines_of(&text, mono(), (MONO_DETAIL, room)));
        lines.fold(0.0, f32::max)
    }

    pub(super) fn detail_width(
        &self,
        look: &Look,
    ) -> f32 {
        let wide = |text: &str, font: Font, size| look.width(text, font, size);
        if let Some(sentence) = self.sentence() {
            return wide(&sentence, font(look.text), DETAIL);
        }
        let place = self.place.map(str::to_owned).into_iter();
        let texts = place.chain(self.subtitle_texts());
        let widths = texts.map(|text| wide(&text, font(look.mono), MONO_DETAIL));
        widths.fold(0.0, f32::max)
    }

    fn subtitle_texts(&self) -> Vec<String> {
        let subtitle = &self.row.subtitle;
        let lines = (0..subtitle.len()).filter_map(|at| subtitle.line(at));
        lines.map(joined).collect()
    }
}

fn joined(segments: &[Segment]) -> String {
    let texts: Vec<&str> = segments.iter().map(|part| part.text.as_str()).collect();
    texts.join(" ")
}

fn flowing(
    segments: &[Segment],
    look: &Look,
) -> StyledText {
    let colored = segments.iter().scan(0, |end, part| {
        let start = *end;
        *end += part.text.len() + 1;
        let style = HighlightStyle::color(look.tone(part.tone));
        Some((start..start + part.text.len(), style))
    });
    StyledText::new(joined(segments)).with_highlights(colored)
}

fn said(
    line: Div,
    look: &Look,
) -> Div {
    if look.is_huge() {
        return line;
    }
    line.flex().overflow_hidden().whitespace_nowrap()
}

fn parts(
    segments: &[Segment],
    look: &Look,
) -> Div {
    let parts = segments.iter().map(|part| {
        div()
            .text_color(look.tone(part.tone))
            .child(part.text.clone())
    });
    div().flex().gap(look.points(GAP)).children(parts)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::look::face::Face;
    use crate::test_support::look::look_at;
    use crate::test_support::rows::{subtitle, thread};

    #[gpui::test]
    fn a_detail_takes_the_lines_its_longest_turn_needs(cx: &mut TestAppContext) {
        let look = look_at(3.0, cx);
        let mut row = thread("a", 0, "Sync");
        assert!(Face::of(&row).detail(&look, 300.0).is_none());
        row.subtitle = subtitle(&["main", "feature/the-prices-of-the-harbour-shop +12"]);
        let mut face = Face::of(&row);
        let lines = face.detail_lines(&look, 300.0);
        assert!(lines > 1.0, "{lines}");
        assert!(face.detail_width(&look) > 300.0);
        face.place = Some("home");
        let placed = face.detail_lines(&look, 300.0);
        assert!((placed - lines - 1.0).abs() < f32::EPSILON, "{placed}");
    }
}
