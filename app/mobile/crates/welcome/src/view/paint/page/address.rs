use gpui::{
    AnyElement, Context, Div, Hsla, IntoElement as _, ParentElement as _,
    StatefulInteractiveElement as _, Styled as _, div, px,
};
use sheet::{Element, ElementRole};

use crate::view::View;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::page::scan::{CAMERA_OFF, NO_CAMERA};
use crate::view::paint::part::sights::element;
use crate::view::paint::part::weight::Weight;
use crate::view::paint::part::wide_button::WideButton;

const HINT: &str =
    "The address is shown with the code. Add a port, like :4000, only if yours is different.";
const HEIGHT: f32 = 58.0;
const ROUND: f32 = 20.0;
const RING: f32 = 2.0;
const LAST: f32 = 3.0;

impl View {
    pub(super) fn address_page(
        &self,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let layout = drawing.easel.layout;
        let field = drawing.at(layout.field(), 1.0);
        let note = drawing.at(layout.typed_at(|blocks| blocks.address_note), 2.0);
        let go = WideButton::new("continue", self.going(), self.weight_of_going(cx));
        let press = cx.listener(|view, _, _, cx| view.ask_at_address(cx));
        let go = drawing.button(go).on_click(press);
        vec![
            drawing.title(
                "What\u{2019}s its address?",
                layout.typed_at(|blocks| blocks.heading),
            ),
            field
                .child(self.address_field(drawing, cx))
                .into_any_element(),
            note.child(self.said(&self.address_hint(), drawing))
                .into_any_element(),
            drawing.foot(LAST, [go]),
        ]
    }

    fn address_field(
        &self,
        drawing: &Drawing<'_>,
        cx: &Context<'_, Self>,
    ) -> Div {
        let (ring, color) = ring(drawing);
        let field = div()
            .relative()
            .flex()
            .items_center()
            .h(px(HEIGHT))
            .rounded(px(ROUND))
            .bg(drawing.look.palette.card())
            .border(px(ring))
            .border_color(color)
            .child(self.address.clone());
        let told = Element {
            value: Some(self.address.read(cx).text().to_owned()),
            ..element("address", "Address", ElementRole::Field)
        };
        drawing.noted(field, told)
    }

    fn address_hint(&self) -> String {
        if self.filming.is_refused() {
            return format!("{CAMERA_OFF}. {NO_CAMERA}");
        }
        HINT.to_owned()
    }

    fn going(&self) -> &'static str {
        if self.can_retry() {
            return "Try again";
        }
        "Continue"
    }

    fn weight_of_going(
        &self,
        cx: &Context<'_, Self>,
    ) -> Weight {
        if self.meeting.is_busy() {
            return Weight::Waiting;
        }
        if self.has_address(cx) {
            return Weight::Main;
        }
        Weight::Off
    }
}

fn ring(drawing: &Drawing<'_>) -> (f32, Hsla) {
    if drawing.scene.is_current {
        return (RING, drawing.look.bright);
    }
    (1.0, drawing.look.palette.border())
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::{Answer, KeyboardHolder};

    use crate::journey::step::Step;
    use crate::view::test_support::opened::{Device, Opened, PHONE, UPRIGHT, WIDE};

    fn keyboard_of(height: f32) -> Answer {
        Answer::Keyboard {
            height,
            duration: 0.25,
            curve: 7,
            holder: KeyboardHolder::Gpui,
        }
    }

    #[gpui::test]
    fn everything_stays_above_the_keyboard(cx: &mut TestAppContext) {
        const CASES: [(Device, f32); 3] = [(PHONE, 336.0), (WIDE, 420.0), (UPRIGHT, 330.0)];
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        for (device, keyboard) in CASES {
            opened.resize(device);
            opened.answer(&keyboard_of(keyboard));
            opened.settle();
            let lowest = opened.one_under_the_other(&["address", "note", "continue"]);
            assert!(lowest < device.1 - keyboard, "{device:?}: {lowest}");
        }
    }
}
