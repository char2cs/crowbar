mod height;
mod measure;
mod words;

use gpui::{
    AnyElement, Div, FontWeight, InteractiveElement, IntoElement, ParentElement, Styled, div,
    prelude::FluentBuilder as _,
};
use sidebar::{Activity, Attention, Font, Row, Titling};
use slotview::{Badges, Segment};
use ui::{FlickerSpinner, Icon, IconName};

use crate::look::Look;
use crate::look::tile::tile;
use crate::page::tally::Tally;

pub(crate) const NAME: f32 = 17.0;
pub(crate) const NAME_LINE: f32 = 22.0;
pub(crate) const GLYPH: f32 = 24.0;
const MONO_NAME: f32 = 15.5;
pub(super) const DETAIL: f32 = 13.5;
pub(super) const DETAIL_LINE: f32 = 18.0;
pub(super) const MONO_DETAIL: f32 = 12.0;
pub(super) const SPINNER: f32 = 17.0;
const GAP: f32 = 5.0;

pub(crate) struct Face<'a> {
    pub(crate) row: &'a Row,
    pub(crate) activity: Activity,
    pub(crate) attention: Attention,
    pub(crate) place: Option<&'a str>,
}

impl<'a> Face<'a> {
    pub(crate) fn of(row: &'a Row) -> Self {
        Self {
            row,
            activity: row.activity,
            attention: row.attention,
            place: None,
        }
    }

    pub(crate) fn parts(
        &self,
        look: &Look,
    ) -> Vec<AnyElement> {
        let glyph = self.glyph(look);
        let text = div()
            .flex_1()
            .min_w_0()
            .child(self.name(look))
            .children(self.detail(look));
        let spinner = self.is_busy().then(|| {
            FlickerSpinner::new(format!("spin-{}", self.row.id.as_str()))
                .size(look.picture(SPINNER))
                .color(look.ink())
                .into_any_element()
        });
        glyph
            .into_iter()
            .chain([text.into_any_element()])
            .chain(self.badges(look))
            .chain(spinner)
            .collect()
    }

    pub(crate) fn tallied(
        row: &'a Row,
        tally: Tally,
    ) -> Self {
        Self {
            activity: tally.activity,
            attention: tally.attention,
            ..Self::of(row)
        }
    }

    pub(super) fn glyph(
        &self,
        look: &Look,
    ) -> Option<AnyElement> {
        let side = look.picture(GLYPH);
        let drawn = |name, color| Icon::new(name).size(side).color(color).into_any_element();
        let lead = Badges::new(&self.row.badges).lead();
        let named = lead.and_then(|badge| {
            let icon = IconName::named(badge.icon.as_deref()?)?;
            Some(drawn(icon, look.tone(badge.tone)))
        });
        if named.is_some() {
            return named;
        }
        if !self.row.is_container() {
            return None;
        }
        let mark = self.row.mark.as_ref().map(|mark| tile(mark, side, look));
        mark.or_else(|| Some(drawn(IconName::Folder, look.ink())))
    }

    pub(super) fn family(
        &self,
        look: &Look,
    ) -> (&'static str, f32) {
        match self.row.font {
            Font::Heading => (look.heading, NAME),
            Font::Mono => (look.mono, MONO_NAME),
            Font::Text => (look.text, NAME),
        }
    }

    fn name(
        &self,
        look: &Look,
    ) -> Div {
        let (family, size) = self.family(look);
        let id = self.row.id.as_str().to_owned();
        clipped(div(), look)
            .debug_selector(move || format!("name {id}"))
            .font_family(family)
            .font_weight(FontWeight::MEDIUM)
            .text_size(Look::size(size))
            .line_height(look.points(NAME_LINE))
            .when(self.row.titling == Titling::Provisional, Styled::italic)
            .child(self.row.shown_label().to_owned())
    }

    fn detail(
        &self,
        look: &Look,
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
        let line = line
            .flex()
            .gap(look.points(GAP))
            .overflow_hidden()
            .whitespace_nowrap();
        let subtitle = &self.row.subtitle;
        if self.place.is_none() && subtitle.is_empty() {
            return None;
        }
        let line = line
            .text_size(Look::size(MONO_DETAIL))
            .font_family(look.mono);
        let place = self
            .place
            .map(|place| div().truncate().child(place.to_owned()));
        let drawn = |at| parts(subtitle.line(at).unwrap_or_default(), look);
        let height = look.points(DETAIL_LINE);
        let turning = look.turns.drawn(subtitle, height, drawn);
        Some(line.children(place).child(turning))
    }

    fn badges(
        &self,
        look: &Look,
    ) -> Vec<AnyElement> {
        let badges = Badges::new(&self.row.badges);
        let texts = badges
            .trailing()
            .filter_map(|badge| Some((badge.text.clone()?, badge.tone)));
        let drawn = texts.map(|(text, tone)| {
            div()
                .flex_none()
                .font_family(look.mono)
                .text_size(Look::size(MONO_DETAIL))
                .text_color(look.tone(tone))
                .child(text)
                .into_any_element()
        });
        drawn.collect()
    }
}

fn clipped(
    name: Div,
    look: &Look,
) -> Div {
    if !look.is_huge() {
        return name.truncate();
    }
    name.overflow_hidden().text_ellipsis().line_clamp(2)
}

fn said(
    line: Div,
    look: &Look,
) -> Div {
    if !look.is_huge() {
        return line.flex().overflow_hidden().whitespace_nowrap();
    }
    line.overflow_hidden().text_ellipsis().line_clamp(2)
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
    use std::time::Instant;

    use gpui::TestAppContext;
    use ui::{Motion, Rotation};

    use super::*;
    use crate::look::turns::Turns;
    use crate::test_support::rows::{folder, thread, working};

    #[gpui::test]
    fn a_row_has_its_words_its_picture_and_what_says_it_is_busy(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let cx = cx.add_empty_window();
        let now = Instant::now();
        let turns = Turns::new(Rotation::new(now), now, Motion::default());
        let look = cx.update(|window, cx| Look::of(window, cx, turns));
        let busy = working(vec![thread("a", 0, "Sync")], &["a"]);
        let cases = [
            (thread("a", 0, "Sync"), 1),
            (folder("f", 0, "Notes"), 2),
            (busy[0].clone(), 2),
        ];
        for (row, parts) in cases {
            assert_eq!(Face::of(&row).parts(&look).len(), parts, "{row:?}");
        }
    }
}
