use gpui::{
    App, Bounds, Context, Div, InteractiveElement as _, IntoElement, MouseButton,
    ParentElement as _, Path, PathBuilder, Pixels, Point, Rgba, Stateful, Styled as _, Window,
    canvas, div, point, px, size,
};

use ui::ClickTarget as _;

use crate::palette::look::{HANDLE_FILL, Look};
use crate::theme_picker::ThemePicker;

const REACH: f32 = 12.0;
const HALF_WIDTH: f32 = 3.0;
const HALF_HEIGHT: f32 = 6.0;
const CORNER: f32 = 2.0;
const FULL_TURN: f32 = 360.0;
const QUARTER_TURN: f32 = 90.0;

fn offset(
    side: f32,
    value: f32,
) -> Point<Pixels> {
    let angle = (value * FULL_TURN - QUARTER_TURN).to_radians();
    let (rise, run) = angle.sin_cos();
    point(px(run * side / 2.0), px(rise * side / 2.0))
}

pub(super) fn grab_box(
    knob: Bounds<Pixels>,
    value: f32,
) -> Bounds<Pixels> {
    let centre = knob.center() + offset(f32::from(knob.size.width), value);
    Bounds::centered_at(centre, size(px(REACH), px(REACH)))
}

pub(super) fn handle(
    look: &Look,
    placed: (f32, f32),
    cx: &mut Context<'_, ThemePicker>,
) -> Stateful<Div> {
    let (side, value) = placed;
    let whole = Bounds::new(Point::default(), size(px(side), px(side)));
    let grab = grab_box(whole, value);
    let press = cx.listener(|picker: &mut ThemePicker, _, _, cx: &mut Context<'_, _>| {
        cx.stop_propagation();
        picker.grab_handle();
    });
    div()
        .id("theme-knob-handle")
        .absolute()
        .left(grab.origin.x)
        .top(grab.origin.y)
        .size(px(REACH))
        .cursor_pointer()
        .debug_selector(|| "theme-knob-handle".into())
        .click_target()
        .on_mouse_down(MouseButton::Left, press)
        .child(bar(look.tone(HANDLE_FILL), value))
}

fn bar(
    ink: Rgba,
    value: f32,
) -> impl IntoElement {
    let paint = move |bounds: Bounds<Pixels>, (), window: &mut Window, _: &mut App| {
        paint_bar(window, bounds.center(), (ink, value));
    };
    canvas(|_, _, _| (), paint).size_full()
}

fn paint_bar(
    window: &mut Window,
    centre: Point<Pixels>,
    shown: (Rgba, f32),
) {
    let (ink, value) = shown;
    if let Some(path) = outline(centre, value) {
        window.paint_path(path, ink);
    }
}

fn outline(
    centre: Point<Pixels>,
    value: f32,
) -> Option<Path> {
    let (sin, cos) = (value * FULL_TURN).to_radians().sin_cos();
    let at = |x: f32, y: f32| centre + point(px(x * cos - y * sin), px(x * sin + y * cos));
    let (right, bottom) = (HALF_WIDTH, HALF_HEIGHT);
    let (inner_x, inner_y) = (right - CORNER, bottom - CORNER);
    let mut path = PathBuilder::fill();
    path.move_to(at(-inner_x, -bottom));
    path.line_to(at(inner_x, -bottom));
    path.curve_to(at(right, -inner_y), at(right, -bottom));
    path.line_to(at(right, inner_y));
    path.curve_to(at(inner_x, bottom), at(right, bottom));
    path.line_to(at(-inner_x, bottom));
    path.curve_to(at(-right, inner_y), at(-right, bottom));
    path.line_to(at(-right, -inner_y));
    path.curve_to(at(-inner_x, -bottom), at(-right, -bottom));
    path.close();
    path.build().ok()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_handle_rides_the_rim_clockwise_from_the_top() {
        const CASES: &[(f32, [f32; 2])] = &[
            (0.0, [39.0, 0.0]),
            (0.25, [78.0, 39.0]),
            (0.5, [39.0, 78.0]),
            (0.75, [0.0, 39.0]),
        ];
        let knob = Bounds::new(Point::default(), size(px(78.0), px(78.0)));
        for &(value, [x, y]) in CASES {
            let centre = grab_box(knob, value).center();
            let off = (f32::from(centre.x) - x).abs() + (f32::from(centre.y) - y).abs();
            assert!(off < 0.01, "{value}: {centre:?}");
            assert!(outline(centre, value).is_some(), "{value}");
        }
    }
}
