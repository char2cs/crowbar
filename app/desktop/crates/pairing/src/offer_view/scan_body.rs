use gpui::{Div, InteractiveElement as _, ParentElement, SharedString, Styled, div, px};
use store::Offer;
use ui::Palette;
use ui::text_size;

use crate::look::{LABEL_GAP, TEXT};
use crate::offer_view::code_picture::code_picture;
use crate::offer_view::offer_body::{NO_ADDRESS, address_label};
use crate::offer_view::scan::Scan;
use crate::stage::stage_widgets::muted;

const LEAD: &str = "Point your phone’s camera at it";
const LABEL_TEXT: gpui::Rems = text_size::of(11.0);
const VALUE_TEXT: gpui::Rems = text_size::of(12.0);
const SIDE_GAP: gpui::Pixels = px(20.0);
const TYPED_GAP: gpui::Pixels = px(8.0);
const GROUPS_IN_A_ROW: usize = 3;

fn typed(
    label: &'static str,
    palette: &Palette,
    values: &[String],
    mono: &'static str,
) -> Div {
    let name = muted(palette).text_size(LABEL_TEXT).child(label);
    let values = values.iter().map(|value| {
        div()
            .text_size(VALUE_TEXT)
            .font_family(mono)
            .child(SharedString::from(value.clone()))
    });
    div().flex().flex_col().child(name).children(values)
}

fn addresses(
    offer: &Offer,
    (palette, mono): (&Palette, &'static str),
) -> Div {
    let field = typed(
        address_label(offer.addresses.len()),
        palette,
        &offer.addresses,
        mono,
    );
    if offer.addresses.is_empty() {
        return field.child(muted(palette).text_size(VALUE_TEXT).child(NO_ADDRESS));
    }
    field
}

fn two_rows(fingerprint: &str) -> Vec<String> {
    let middle = fingerprint.match_indices(' ').nth(GROUPS_IN_A_ROW - 1);
    let rows = middle.map(|(at, _)| fingerprint.split_at(at));
    rows.map_or_else(
        || vec![fingerprint.to_owned()],
        |(first, second)| vec![first.to_owned(), second.trim_start().to_owned()],
    )
}

fn by_hand(
    offer: &Offer,
    (palette, mono): (&Palette, &'static str),
) -> Div {
    let code = std::slice::from_ref(&offer.code);
    let fingerprint = two_rows(&offer.fingerprint);
    let until = format!("Works once, until {}.", offer.until);
    div()
        .flex()
        .flex_col()
        .gap(TYPED_GAP)
        .child(addresses(offer, (palette, mono)))
        .child(typed("Pairing code", palette, code, mono))
        .child(typed("Fingerprint", palette, &fingerprint, mono))
        .child(muted(palette).text_size(LABEL_TEXT).child(until))
}

pub(super) fn scan_body(
    offer: &Offer,
    scan: Scan,
    look: (&Palette, &'static str),
    scale: f32,
) -> Div {
    let words = div()
        .flex()
        .flex_col()
        .flex_1()
        .min_w_0()
        .gap(LABEL_GAP + TYPED_GAP)
        .child(div().text_size(TEXT).child(LEAD))
        .child(by_hand(offer, look));
    div()
        .flex()
        .items_center()
        .gap(SIDE_GAP)
        .child(code_picture(scan, scale).debug_selector(|| "device-offer-code".into()))
        .child(words)
}

#[cfg(test)]
mod tests {
    use gpui::{IntoElement, TestAppContext};
    use ui::{Surface, Theme};

    use super::*;

    struct Shown(Offer);

    impl gpui::Render for Shown {
        fn render(
            &mut self,
            window: &mut gpui::Window,
            cx: &mut gpui::Context<'_, Self>,
        ) -> impl IntoElement {
            let palette = Theme::of(window, cx).palette(Surface::Window);
            let scan = Scan::of(&self.0).into_iter();
            let bodies = scan.map(|scan| scan_body(&self.0, scan, (&palette, "mono"), 1.0));
            div().w(px(480.0)).children(bodies)
        }
    }

    #[test]
    fn a_fingerprint_reads_in_two_rows_of_three_groups() {
        let rows = two_rows("SHA256:7c1e 94ab 0011 2233 4455 6677");
        assert_eq!(rows, ["SHA256:7c1e 94ab 0011", "2233 4455 6677"]);
        assert_eq!(two_rows("SHA256:7c1e"), ["SHA256:7c1e"]);
    }

    #[gpui::test]
    fn the_words_stand_beside_the_code(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let offer = Offer {
            code: "482 913".to_owned(),
            until: "1:15 AM".to_owned(),
            addresses: vec!["192.168.1.4:3737".to_owned()],
            fingerprint: "SHA256:7c1e".to_owned(),
            link: String::new(),
            picture: vec!["1".repeat(21); 21],
        };
        let (_, cx) = cx.add_window_view(|_, _| Shown(offer));
        let code = cx.debug_bounds("device-offer-code").unwrap();
        assert!(code.right() < px(480.0) - SIDE_GAP, "{code:?}");
    }
}
