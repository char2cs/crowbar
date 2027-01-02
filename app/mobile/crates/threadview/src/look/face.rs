mod detail;
pub(crate) mod fit;
mod height;
pub(crate) mod label;
mod marks;
mod measure;
mod words;

use gpui::{
    AnyElement, Div, FontWeight, InteractiveElement, IntoElement, ParentElement, Styled, div,
    prelude::FluentBuilder as _,
};
use sidebar::{Activity, Attention, Font, Row, Titling};
use ui::{Icon, IconName};

use crate::look::Look;
use crate::look::face::fit::Fit;
use crate::look::face::fit::seat::Seat;
use crate::look::face::fit::seating::Seating;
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
        seat: Seat,
        end: Option<AnyElement>,
    ) -> Vec<AnyElement> {
        let fit = self.fit(look, seat);
        let words = div().flex_1().min_w_0().child(self.name(look, &fit));
        let detail = self.detail(look, fit.words);
        let (glyph, marks) = (self.glyph(look).into_iter(), self.marks(look, end));
        if fit.seating == Seating::Beside {
            let words = words.children(detail).into_any_element();
            return glyph.chain([words]).chain(marks).collect();
        }
        let below = self.below(look, seat, &fit);
        if fit.seating == Seating::Alone {
            let marks = glyph.chain(marks).collect();
            let words = words.children(below.drawn(look, detail, marks));
            return vec![words.into_any_element()];
        }
        let words = words.children(below.drawn(look, detail, marks));
        glyph.chain([words.into_any_element()]).collect()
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
        let named = self.lead().map(|(icon, tone)| drawn(icon, look.tone(tone)));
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
        fit: &Fit,
    ) -> Div {
        let (family, size) = self.family(look);
        let id = self.row.id.as_str().to_owned();
        clipped(div(), look)
            .debug_selector(move || format!("name {id}"))
            .font_family(family)
            .font_weight(FontWeight::MEDIUM)
            .text_size(Look::size(size * fit.share))
            .line_height(look.points(NAME_LINE * fit.share))
            .when(self.row.titling == Titling::Provisional, Styled::italic)
            .child(self.row.shown_label().to_owned())
    }
}

fn clipped(
    name: Div,
    look: &Look,
) -> Div {
    if !look.is_huge() {
        return name.truncate();
    }
    name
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
        let seat = Seat {
            room: 300.0,
            end: 0.0,
        };
        for (row, parts) in cases {
            assert_eq!(
                Face::of(&row).parts(&look, seat, None).len(),
                parts,
                "{row:?}"
            );
        }
    }
}
