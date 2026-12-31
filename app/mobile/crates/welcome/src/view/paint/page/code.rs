use gpui::{
    AnyElement, Context, Div, IntoElement as _, ParentElement as _,
    StatefulInteractiveElement as _, Styled as _, div, px,
};
use sheet::{Element, ElementRole};

use crate::view::View;
use crate::view::act::typing::DIGITS;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::look::Look;
use crate::view::paint::part::sights::element;
use crate::view::paint::part::weight::Weight;
use crate::view::paint::part::wide_button::WideButton;

const HINT: &str = "Six digits, from the same place. A code works once.";
const SLOT: (f32, f32) = (48.0, 60.0);
const GAP: f32 = 8.0;
const ROUND: f32 = 16.0;
const RING: f32 = 2.0;
const DIGIT: f32 = 26.0;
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
        let slots = drawing.at(layout.field(), 1.0);
        let note = drawing.at(layout.typed_at(|blocks| blocks.code_note), 2.0);
        let again = self.can_retry().then(|| {
            let again = WideButton::new("again", "Try again", Weight::Main);
            let press = cx.listener(|view, _, _, cx| view.join(cx));
            drawing.button(again).on_click(press)
        });
        vec![
            drawing.title("Now the code", layout.typed_at(|blocks| blocks.heading)),
            slots.child(self.code_field(drawing)).into_any_element(),
            note.child(self.code_words(drawing)).into_any_element(),
            drawing.foot(LAST, again),
        ]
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
        let (width, height) = RULE;
        let rule = div().w(px(width)).h(px(height)).rounded(px(1.0));
        let typed = div().absolute().inset_0().opacity(0.0);
        let slots = div()
            .relative()
            .flex()
            .items_center()
            .gap(px(GAP))
            .font_family(look.mono)
            .text_size(px(DIGIT))
            .opacity(self.code_shown())
            .children((0..HALF).map(slot))
            .child(rule.bg(look.quiet))
            .children((HALF..DIGITS).map(slot))
            .child(typed.child(self.code.clone()));
        let told = Element {
            value: Some(self.handed_in.clone()),
            ..element("code", "Pairing code", ElementRole::Field)
        };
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

fn slot(look: &Look) -> Div {
    let (width, height) = SLOT;
    div()
        .flex()
        .items_center()
        .justify_center()
        .w(px(width))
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
