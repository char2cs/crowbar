use gpui::prelude::FluentBuilder as _;
use gpui::{AnyElement, Context, Div, ParentElement as _, Styled, div, px, relative};
use ui::{PartRole, ReadPart};

use crate::view::View;
use crate::view::act::typing::DIGITS;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::look::Look;
use crate::view::paint::part::wide_button::below;

const HINT: &str = "Six digits, from the same place. A code works once.";
const SLOT: (f32, f32) = (48.0, 60.0);
const GAP: f32 = 8.0;
const ROUND: f32 = 16.0;
const RING: f32 = 2.0;
const DIGIT: f32 = 26.0;
const LINE: f32 = 1.3;
const RULE: (f32, f32) = (10.0, 2.0);
const HALF: usize = DIGITS / 2;
const WHILE_PAIRING: f32 = 0.6;
const LAST: f32 = 3.0;

impl View {
    pub(super) fn code_page(
        &self,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let layout = drawing.easel.layout;
        let title = layout.typed_at(|blocks| blocks.heading);
        let note = layout.typed_at(|blocks| blocks.code_note);
        let again = self.again(drawing, cx);
        let pieces = vec![
            drawing.title("Now the code", title),
            (layout.field(), 1.0, self.code_field(drawing)),
            (note, 2.0, self.code_words(drawing)),
        ];
        drawing.laid(pieces, Some((LAST, below(again))))
    }

    fn code_words(
        &self,
        drawing: &Drawing<'_>,
    ) -> Div {
        if self.meeting.is_busy() {
            return drawing.waiting("Pairing");
        }
        self.said(HINT, drawing)
    }

    fn code_field(
        &self,
        drawing: &Drawing<'_>,
    ) -> Div {
        let look = drawing.look;
        let slot = |at: usize| {
            let digit = self.handed_in.get(at..=at).unwrap_or_default();
            self.ringed(slot(look), at, look).child(digit.to_owned())
        };
        let typed = div().absolute().inset_0().opacity(0.0);
        let slots = halves((0..DIGITS).map(slot).collect(), look)
            .relative()
            .font_family(look.mono)
            .text_size(px(DIGIT * look.scale))
            .when(look.is_grown(), |field| field.line_height(relative(LINE)))
            .opacity(self.code_shown())
            .child(typed.child(self.code.clone()));
        let told = ReadPart::new("code", "Pairing code", PartRole::Field);
        let told = told.valued(Some(self.handed_in.clone()));
        drawing.noted(slots, told)
    }

    fn code_shown(&self) -> f32 {
        if self.meeting.is_busy() {
            return WHILE_PAIRING;
        }
        1.0
    }

    fn ringed(
        &self,
        slot: Div,
        at: usize,
        look: &Look,
    ) -> Div {
        let is_next = at == self.handed_in.len() && !self.meeting.is_busy();
        if is_next {
            return slot.border(px(RING)).border_color(look.bright);
        }
        slot.border_1().border_color(look.palette.border())
    }
}

fn halves(
    mut slots: Vec<Div>,
    look: &Look,
) -> Div {
    let row = || div().flex().items_center().gap(px(GAP));
    let second = slots.split_off(HALF);
    if look.is_large() {
        let rows = [slots, second].map(|half| row().children(half));
        return div().flex().flex_col().gap(px(GAP)).children(rows);
    }
    let (width, height) = RULE;
    let rule = div().w(px(width)).h(px(height)).rounded(px(1.0));
    let rule = rule.bg(look.quiet);
    row().children(slots).child(rule).children(second)
}

fn slot(look: &Look) -> Div {
    let (width, height) = SLOT;
    let height = height.max(DIGIT * look.scale * LINE);
    let slot = div()
        .w(px(width))
        .when(look.is_large(), |slot| slot.w_0().flex_1());
    slot.flex()
        .items_center()
        .justify_center()
        .h(px(height))
        .rounded(px(ROUND))
        .bg(look.palette.card())
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::journey::step::Step;
    use crate::view::test_support::opened::{Opened, PHONE, UPRIGHT, WIDE};

    #[gpui::test]
    fn there_are_six_places_and_only_digits_fill_them(cx: &mut TestAppContext) {
        const CASES: [(&str, &str); 4] =
            [("4", "4"), ("8a", "48"), (" 2-9", "4829"), ("1", "48291")];
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        opened.change(|view, cx| view.go_to(Step::Code, cx));
        for (typed, wanted) in CASES {
            opened.write(typed);
            assert_eq!(opened.value_of("code"), wanted, "{typed}");
        }
        for device in [PHONE, WIDE, UPRIGHT] {
            opened.resize(device);
            let field = opened.frame_of("code");
            assert_eq!((field.width, field.height), (346.0, 60.0), "{device:?}");
        }
    }
}
