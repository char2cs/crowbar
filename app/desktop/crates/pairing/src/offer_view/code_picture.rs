use gpui::{
    Bounds, Div, IntoElement, ParentElement, Pixels, Point, Styled, Window, black, canvas, div,
    fill, point, px, size, white,
};

use crate::offer_view::scan::{Scan, count};

pub(super) fn code_picture(
    scan: Scan,
    scale: f32,
) -> Div {
    let (module, margin) = (scan.module(scale), scan.margin(scale));
    let side = scan.side(scale);
    let dark = canvas(
        |_, _, _| (),
        move |bounds, (), window, _| paint(&scan, bounds.origin, module, window),
    );
    div()
        .flex_none()
        .size(side)
        .p(margin)
        .rounded_lg()
        .bg(white())
        .child(dark.size_full().into_element())
}

fn paint(
    scan: &Scan,
    origin: Point<Pixels>,
    module: Pixels,
    window: &mut Window,
) {
    let scale = window.scale_factor();
    let snap = |at: Pixels| px((f32::from(at) * scale).round() / scale);
    let origin = point(snap(origin.x), snap(origin.y));
    for (column, row, length) in scan.dark_runs() {
        let at = origin + point(module * count(column), module * count(row));
        let run = Bounds::new(at, size(module * count(length), module));
        window.paint_quad(fill(run, black()));
    }
}

#[cfg(test)]
mod tests {
    use gpui::{InteractiveElement as _, TestAppContext};
    use store::Offer;

    use super::*;

    struct Shown(Scan);

    impl gpui::Render for Shown {
        fn render(
            &mut self,
            window: &mut Window,
            _: &mut gpui::Context<'_, Self>,
        ) -> impl IntoElement {
            let picture = code_picture(self.0.clone(), window.scale_factor());
            div().child(picture.debug_selector(|| "code".into()))
        }
    }

    #[gpui::test]
    fn the_code_is_a_square_with_room_for_its_margin(cx: &mut TestAppContext) {
        let offer = Offer {
            code: String::new(),
            until: String::new(),
            addresses: Vec::new(),
            fingerprint: String::new(),
            link: String::new(),
            picture: vec!["1".repeat(21); 21],
        };
        let scan = Scan::of(&offer).unwrap();
        let shown = scan.clone();
        let (_, cx) = cx.add_window_view(|_, _| Shown(shown));
        let scale = cx.update(|window, _| window.scale_factor());
        let code = cx.debug_bounds("code").unwrap();
        assert_eq!(code.size, size(scan.side(scale), scan.side(scale)));
        assert_eq!(scan.side(scale), scan.module(scale) * 29.0);
    }
}
