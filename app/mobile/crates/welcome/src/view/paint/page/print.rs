use gpui::{
    AnyElement, Context, Div, ParentElement as _, StatefulInteractiveElement as _, Styled as _,
    div, font, px,
};
use ui::{PartRole, ReadPart};

use crate::journey::step::Step;
use crate::journey::stop_of;
use crate::layout::block::Place;
use crate::meeting::computer::Computer;
use crate::view::View;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::part::weight::Weight;
use crate::view::paint::part::wide_button::{WideButton, below};

const HINT: &str = "The same fingerprint is on the computer, next to the code.";
const ROUND: f32 = 24.0;
const PADDING: (f32, f32) = (26.0, 14.0);
const GAP: f32 = 16.0;
const LETTERS: (f32, f32) = (23.0, 28.0);
const IN_A_ROW: usize = 3;
const LAST: f32 = 3.0;

impl View {
    pub(super) fn print_page(
        &self,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let groups = self.meeting.computer.as_ref().map(Computer::fingerprint);
        let layout = drawing.easel.layout;
        let place = layout.at(|blocks| blocks.fingerprint);
        let shown = fingerprint(&groups.unwrap_or_default(), place, drawing);
        let note = layout.at(|blocks| blocks.print_note);
        let yes = WideButton::new("matches", "It matches", Weight::Main);
        let no = WideButton::new("differs", "It\u{2019}s different", Weight::Quiet);
        let go_on = cx.listener(|view, _, _, cx| view.go_to(Step::Code, cx));
        let doubt = cx.listener(|view, _, _, cx| view.doubt_address(cx));
        let buttons = [
            drawing.button(yes).on_click(go_on),
            drawing.button(no).on_click(doubt),
        ];
        let pieces = vec![
            drawing.title("Is this the one?", layout.at(|blocks| blocks.heading)),
            (note, 1.0, self.said(HINT, drawing)),
            (place, 2.0, shown),
        ];
        drawing.laid(pieces, Some((LAST, below(buttons))))
    }
}

fn row(groups: &[String]) -> Div {
    let cell = |group: &String| {
        let cell = div().flex().flex_1().justify_center();
        cell.child(group.clone())
    };
    div().flex().children(groups.iter().map(cell))
}

fn in_a_row(
    groups: &[String],
    room: f32,
    drawing: &Drawing<'_>,
) -> usize {
    let (size, _) = LETTERS;
    let size = size * drawing.look.scale;
    let mono = font(drawing.look.mono);
    let widths = groups
        .iter()
        .map(|group| drawing.easel.fitting.width(group, &mono, size));
    let widest = widths.fold(0.0, f32::max) + size;
    let fits = |count: &usize| stop_of(*count) * widest <= room;
    let mut fewer = (1..IN_A_ROW).rev();
    if !drawing.look.is_grown() || fits(&IN_A_ROW) {
        return IN_A_ROW;
    }
    fewer.find(fits).unwrap_or(1)
}

fn fingerprint(
    groups: &[String],
    (_, _, width): Place,
    drawing: &Drawing<'_>,
) -> Div {
    let look = drawing.look;
    let ((down, along), (size, line)) = (PADDING, LETTERS);
    let count = in_a_row(groups, 2.0f32.mul_add(-along, width), drawing);
    let shown = div()
        .relative()
        .flex()
        .flex_col()
        .gap(px(GAP))
        .py(px(down))
        .px(px(along))
        .rounded(px(ROUND))
        .bg(look.palette.card())
        .border_1()
        .border_color(look.palette.border())
        .font_family(look.mono)
        .text_size(px(size * look.scale))
        .line_height(px(line * look.scale))
        .children(groups.chunks(count).map(row));
    let told = ReadPart::new("fingerprint", groups.join(" "), PartRole::Text);
    drawing.noted(shown, told)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::meeting::introduction::Introduction;
    use crate::view::test_support::opened::{Opened, PHONE, UPRIGHT, WIDE};

    const PRINT: &str = "0123 4567 89ab cdef 0123 4567";

    #[gpui::test]
    fn the_last_24_digits_stand_in_two_rows_over_the_buttons(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        let introduction = Introduction::Address {
            endpoint: "studio-mac.local:3737".to_owned(),
            fingerprint: format!("SHA-256 end: {PRINT}"),
        };
        opened.change(|view, cx| {
            view.meeting.computer = Some(Computer::known_by(introduction));
            view.go_to(Step::Print, cx);
        });
        for device in [PHONE, WIDE, UPRIGHT] {
            opened.resize(device);
            let shown = opened.label_of("fingerprint");
            assert_eq!(shown, PRINT);
            let (shown, yes) = (opened.frame_of("fingerprint"), opened.frame_of("matches"));
            assert!((shown.height - 124.0).abs() < 1.0, "{shown:?}");
            assert!(shown.y + shown.height < yes.y, "{device:?}");
        }
    }
}
