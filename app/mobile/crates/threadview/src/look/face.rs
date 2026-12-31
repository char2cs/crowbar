use gpui::{
    AnyElement, Div, FontWeight, IntoElement, ParentElement, Styled, div,
    prelude::FluentBuilder as _,
};
use sidebar::{Activity, Attention, Font, OperationPhase, Row, Titling};
use slotview::{Badges, Segment};
use ui::{FlickerSpinner, Icon, IconName};

use crate::look::Look;
use crate::look::tile::tile;

pub(crate) const NAME: f32 = 17.0;
pub(crate) const NAME_LINE: f32 = 22.0;
pub(crate) const GLYPH: f32 = 24.0;
const MONO_NAME: f32 = 15.5;
const DETAIL: f32 = 13.5;
const DETAIL_LINE: f32 = 18.0;
const MONO_DETAIL: f32 = 12.0;
const SPINNER: f32 = 17.0;
const GAP: f32 = 5.0;
const WAITS: &str = "Waiting for you";
const WORKS: &str = "Working";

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

    pub(crate) fn words(&self) -> Option<String> {
        let state = match (self.attention, self.is_busy()) {
            (Attention::Needed, _) => Some(WAITS.to_owned()),
            (Attention::Unneeded, true) => Some(WORKS.to_owned()),
            (Attention::Unneeded, false) => None,
        };
        let subtitle = &self.row.subtitle;
        let lines = (0..subtitle.len()).filter_map(|at| subtitle.line(at));
        let lines = lines.map(|line| {
            let texts: Vec<&str> = line.iter().map(|part| part.text.as_str()).collect();
            texts.join(" ")
        });
        let told: Vec<String> = [self.failure(), self.place.map(str::to_owned), state]
            .into_iter()
            .flatten()
            .chain(self.row.waiting_move())
            .chain(lines.filter(|line| !line.is_empty()))
            .collect();
        (!told.is_empty()).then(|| told.join(", "))
    }

    fn is_busy(&self) -> bool {
        let runs = self
            .row
            .operation
            .as_ref()
            .is_some_and(|operation| operation.phase == OperationPhase::Running);
        runs || self.activity == Activity::Working
    }

    fn failure(&self) -> Option<String> {
        match &self.row.operation.as_ref()?.phase {
            OperationPhase::Failed { reason } => Some(reason.clone()),
            OperationPhase::Running => None,
        }
    }

    fn glyph(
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

    fn name(
        &self,
        look: &Look,
    ) -> Div {
        let (family, size) = match self.row.font {
            Font::Heading => (look.heading, NAME),
            Font::Mono => (look.mono, MONO_NAME),
            Font::Text => (look.text, NAME),
        };
        div()
            .truncate()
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
        let line = div()
            .flex()
            .gap(look.points(GAP))
            .overflow_hidden()
            .whitespace_nowrap()
            .text_size(Look::size(DETAIL))
            .line_height(look.points(DETAIL_LINE))
            .text_color(look.quiet());
        if let Some(reason) = self.failure() {
            return Some(line.child(reason));
        }
        if self.attention == Attention::Needed {
            return Some(line.child(WAITS));
        }
        if let Some(waits) = self.row.waiting_move() {
            return Some(line.child(waits));
        }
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
    use sidebar::Operation;

    use super::*;
    use crate::test_support::rows::thread;

    fn failed(reason: &str) -> Row {
        let mut row = thread("a", 0, "Sync");
        let reason = reason.to_owned();
        row.operation = Some(Operation {
            label: "Sync".to_owned(),
            phase: OperationPhase::Failed { reason },
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    fn moving(attention: Attention) -> Row {
        let mut row = in_state(Activity::Working, attention);
        row.pending_move = Some("feat".to_owned());
        row
    }

    fn in_state(
        activity: Activity,
        attention: Attention,
    ) -> Row {
        let mut row = thread("a", 0, "Sync");
        (row.activity, row.attention) = (activity, attention);
        row
    }

    #[test]
    fn a_row_says_in_words_what_its_marks_show() {
        let cases = [
            (in_state(Activity::Idle, Attention::Unneeded), None),
            (
                in_state(Activity::Working, Attention::Unneeded),
                Some(WORKS),
            ),
            (in_state(Activity::Working, Attention::Needed), Some(WAITS)),
            (failed("No provider"), Some("No provider")),
            (
                moving(Attention::Unneeded),
                Some("Working, Moving to feat after this turn"),
            ),
            (
                moving(Attention::Needed),
                Some("Waiting for you, Moving to feat after this turn"),
            ),
        ];
        for (row, wanted) in cases {
            assert_eq!(Face::of(&row).words().as_deref(), wanted, "{row:?}");
        }
    }

    #[test]
    fn a_found_row_says_where_it_is() {
        let row = in_state(Activity::Working, Attention::Unneeded);
        let face = Face {
            place: Some("home/crowbar"),
            ..Face::of(&row)
        };
        assert_eq!(face.words().as_deref(), Some("home/crowbar, Working"));
    }
}
