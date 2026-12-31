use gpui::{
    AnyElement, Background, Bounds, Corners, Edges, Hsla, IntoElement as _, PaintQuad, Pixels,
    ScrollHandle, Styled as _, canvas, fill, linear_color_stop, linear_gradient, px,
};

use crate::code_page::bar::reach_of;
use ui::Palette;

pub(super) const CORNERS: f32 = 26.0;
const WIDTH: f32 = 2.0 * CORNERS;
const CLEAR_AT: f32 = 0.6;
const TO_THE_RIGHT: f32 = 90.0;
const TO_THE_LEFT: f32 = 270.0;

pub(super) fn color_of(palette: &Palette) -> Hsla {
    palette
        .pane_chrome_bg()
        .blend(palette.sidebar_element_idle())
}

pub(super) fn fades(
    scroll: &ScrollHandle,
    bar: Hsla,
) -> AnyElement {
    let scroll = scroll.clone();
    canvas(
        move |frame, _, _| {
            let reach = reach_of(&scroll);
            [
                before(frame, fade((bar, reach.before), TO_THE_RIGHT)),
                after(frame, fade((bar, reach.after), TO_THE_LEFT)),
            ]
        },
        |_, sides, window, _| sides.into_iter().for_each(|side| window.paint_quad(side)),
    )
    .absolute()
    .inset_0()
    .into_any_element()
}

fn fade(
    (bar, hidden): (Hsla, f32),
    angle: f32,
) -> Background {
    let seen = (hidden / WIDTH).min(1.0);
    let from = linear_color_stop(bar.opacity(seen), 0.0);
    let to = linear_color_stop(bar.opacity(0.0), CLEAR_AT);
    linear_gradient(angle, from, to)
}

fn before(
    mut frame: Bounds<Pixels>,
    look: Background,
) -> PaintQuad {
    frame.size.width = px(WIDTH);
    fill(frame, look).corner_radii(Corners {
        top_left: px(CORNERS),
        bottom_left: px(CORNERS),
        ..Corners::default()
    })
}

fn after(
    frame: Bounds<Pixels>,
    look: Background,
) -> PaintQuad {
    let left = frame.size.width - px(WIDTH);
    let end = frame.extend(Edges {
        left: -left,
        ..Edges::default()
    });
    fill(end, look)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::screen::Screen;

    fn drawn(screen: &mut Screen<'_>) -> [bool; 2] {
        let (bar, quads) = screen.cx.update(|window, cx| {
            let palette = Theme::of(window, cx).palette(Surface::Window);
            (color_of(&palette), window.painted_quads())
        });
        [TO_THE_RIGHT, TO_THE_LEFT].map(|side| {
            let whole = fade((bar, WIDTH), side);
            quads.iter().any(|quad| quad.background == whole)
        })
    }

    #[gpui::test]
    fn tabs_fade_only_at_the_end_where_more_are_hidden(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("0.rs");
        screen.come_to_rest();
        assert_eq!(drawn(&mut screen), [false, false], "a lone tab fits");
        for nth in 1..9 {
            screen.open_file(&format!("{nth}.rs"));
        }
        let cases = [
            ("0.rs", [false, true]),
            ("4.rs", [true, true]),
            ("8.rs", [true, false]),
        ];
        for (tab, faded) in cases {
            screen.show_tab(tab);
            screen.come_to_rest();
            assert_eq!(drawn(&mut screen), faded, "{tab}");
        }
    }
}
