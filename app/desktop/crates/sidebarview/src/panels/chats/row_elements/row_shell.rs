use gpui::{
    Div, ElementId, FontWeight, Hsla, InteractiveElement, MouseButton, Stateful, Styled, div, px,
    transparent_black,
};
use ui::{ClickTarget as _, Palette, radius};

use ui::text_size;

use crate::sidebar::{INDENT_STEP, ROW_HEIGHT, ROW_MARGIN_X, ROW_MARGIN_Y, claim_press};

pub(crate) const GAP: f32 = 6.0;
const PADDING: f32 = 6.0;
const HOVER_INK: f32 = 0.08;

pub(crate) fn row_wash(palette: &Palette) -> Hsla {
    palette.foreground().opacity(HOVER_INK)
}

pub(crate) fn washed_on_hover<E: InteractiveElement>(
    row: E,
    palette: &Palette,
) -> E {
    let wash = row_wash(palette);
    row.hover(move |style| style.bg(wash))
}

const BORDER: f32 = 1.0;

pub(crate) fn text_inset(depth: u8) -> f32 {
    let margins = 2.0 * ROW_MARGIN_X + f32::from(depth) * INDENT_STEP;
    margins + 2.0 * (PADDING + BORDER)
}

pub(crate) fn row_shell(
    id: ElementId,
    depth: u8,
    palette: &Palette,
) -> Stateful<Div> {
    div()
        .id(id)
        .relative()
        .flex()
        .items_center()
        .gap(px(GAP))
        .h(text_size::of(ROW_HEIGHT))
        .min_h(px(ROW_HEIGHT))
        .ml(px(ROW_MARGIN_X + f32::from(depth) * INDENT_STEP))
        .mr(px(ROW_MARGIN_X))
        .my(px(ROW_MARGIN_Y))
        .px(px(PADDING))
        .rounded(radius::LG)
        .border_1()
        .border_color(transparent_black())
        .font_weight(FontWeight::MEDIUM)
        .text_color(palette.foreground())
        .on_mouse_down(MouseButton::Left, claim_press)
        .click_target()
}

pub(crate) fn selected_look(
    shell: Stateful<Div>,
    palette: &Palette,
) -> Stateful<Div> {
    shell
        .bg(palette.sidebar_selected())
        .text_color(palette.sidebar_selected_foreground())
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{
        Bounds, Modifiers, ParentElement, Pixels, Quad, ScaledPixels, TestAppContext,
        VisualTestContext,
    };
    use ui::{Motion, Surface, Theme};

    use super::*;
    use crate::test_support::prelude::*;
    use crate::test_support::{measure, press};

    type Wash = (Hsla, f32);

    const FADE: Duration = Duration::from_millis(100);

    fn covers(
        quad: &Quad,
        area: Bounds<ScaledPixels>,
    ) -> bool {
        let wide = quad.bounds.size.width.as_f32() > area.size.width.as_f32() / 2.0;
        let tall = quad.bounds.size.height.as_f32() > area.size.height.as_f32() / 2.0;
        wide && tall && area.union(&quad.bounds) == area
    }

    fn wash_of(
        quad: &Quad,
        scale: f32,
    ) -> Option<Wash> {
        let fill = quad.background.as_solid().filter(|fill| fill.a > 0.0)?;
        Some((fill, quad.corner_radii.top_left.as_f32() / scale))
    }

    fn hovered(
        cx: &mut VisualTestContext,
        within: Bounds<Pixels>,
    ) -> Option<Wash> {
        cx.simulate_mouse_move(within.center(), None, Modifiers::none());
        cx.run_until_parked();
        for step in [Duration::ZERO, FADE] {
            cx.executor().advance_clock(step);
            cx.update(|window, _| window.refresh());
            cx.run_until_parked();
        }
        cx.update(|window, _| {
            let scale = window.scale_factor();
            let quads = window.painted_quads();
            let area = within.scale(scale);
            let rows = quads.iter().filter(|quad| covers(quad, area));
            rows.filter_map(|quad| wash_of(quad, scale)).next_back()
        })
    }

    fn at(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Option<Wash> {
        let within = cx.debug_bounds(selector).expect(selector);
        hovered(cx, within)
    }

    #[gpui::test]
    fn a_row_is_the_spec_height_plus_its_vertical_margin(cx: &mut TestAppContext) {
        let bounds = measure(cx, |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            row_shell("row".into(), 0, palette).child("label")
        });
        assert_eq!(f32::from(bounds.size.height), 40.0);
    }

    #[gpui::test]
    fn every_sidebar_row_hovers_with_the_back_button_s_fill(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let ink =
            cx.update(|window, cx| Theme::of(window, cx).palette(Surface::Chrome).foreground());
        let back_fill = Some((ink.opacity(0.08), f32::from(radius::LG)));
        let main = sidebar.read_with(cx, |this, _| this.row_bounds.of(&RowId::from("main")));
        let mut found = vec![("tree row", hovered(cx, main.expect("main")))];
        found.push(("new thread", at(cx, "foot-new-thread-inv")));
        press(cx, "space-button");
        let overview = [
            "rail-back",
            "rail-add-host",
            "overview-new",
            "space-row-website",
        ];
        found.extend(overview.map(|row| (row, at(cx, row))));
        press(cx, "space-search");
        cx.simulate_input("a");
        cx.run_until_parked();
        let hits = [
            "space-hit-main",
            "space-hit-chat",
            "space-hit-working",
            "space-hit-folder",
            "space-hit-child",
            "space-hit-demo",
        ];
        let hit = hits.into_iter().find(|hit| cx.debug_bounds(hit).is_some());
        found.push(("search result", at(cx, hit.expect("a hit"))));
        let wrong: Vec<_> = found
            .into_iter()
            .filter(|(_, wash)| *wash != back_fill)
            .collect();
        assert!(wrong.is_empty(), "wanted {back_fill:?}, got {wrong:#?}");
    }
}
