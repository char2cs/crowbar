use std::sync::Arc;

use gpui::{
    Bounds, Div, InteractiveElement as _, IntoElement, ParentElement as _, Pixels, RenderImage,
    Styled as _, Window, canvas, div, linear_color_stop, linear_gradient, px, rgba, size,
};

use crate::knob::texture_knob::dial::tick_ring::COUNT;
use crate::palette::look::{DISC_SHEEN, Look, TICK_FILL, blit};

const DISC: f32 = 0.6;
const INSET: f32 = 0.2;
const TICK: f32 = 4.0;
const TICK_ANGLE: f32 = 22.5;
const SHEEN_ANGLE: f32 = 315.0;
const SHEEN_REACH: [f32; 2] = [-0.1, 1.1];
const BORDER_SHARE: f32 = 0.5;

pub(in super::super) fn ticks(
    look: &Look,
    side: f32,
    shown: [f32; COUNT],
) -> impl Iterator<Item = Div> {
    let fill = look.tone(TICK_FILL);
    let mut angle = 0.0_f32;
    shown.into_iter().map(move |opacity| {
        let (rise, run) = angle.to_radians().sin_cos();
        angle += TICK_ANGLE;
        let place = |toward: f32| px(side / 2.0 * (1.0 + toward) - TICK / 2.0);
        div()
            .absolute()
            .left(place(run))
            .top(place(rise))
            .size(px(TICK))
            .rounded_full()
            .bg(fill)
            .opacity(opacity)
    })
}

fn centred(side: f32) -> Div {
    div()
        .absolute()
        .left(px(side * INSET))
        .top(px(side * INSET))
        .size(px(side * DISC))
}

pub(in super::super) fn face(
    image: Arc<RenderImage>,
    side: f32,
    opacity: f32,
) -> Div {
    centred(side)
        .opacity(opacity)
        .debug_selector(|| "theme-knob-face".into())
        .child(tile(image))
}

fn tile(image: Arc<RenderImage>) -> impl IntoElement {
    let paint = move |bounds, (), window: &mut Window, _: &mut gpui::App| {
        paint_tile(window, bounds, image);
    };
    canvas(|_, _, _| (), paint).size_full()
}

fn paint_tile(
    window: &mut Window,
    bounds: Bounds<Pixels>,
    image: Arc<RenderImage>,
) {
    let device = u16::try_from(i32::from(image.size(0).width)).unwrap_or(u16::MAX);
    let logical = px(f32::from(device) / window.scale_factor());
    let whole = Bounds::new(bounds.origin, size(logical, logical));
    blit(window, (bounds, whole), bounds.size.width / 2.0, image);
}

pub(in super::super) fn disc(
    look: &Look,
    side: f32,
) -> Div {
    let [from, to] = SHEEN_REACH;
    let sheen = linear_gradient(
        SHEEN_ANGLE,
        linear_color_stop(rgba(0), from),
        linear_color_stop(look.tone(DISC_SHEEN), to),
    );
    centred(side)
        .rounded_full()
        .border_1()
        .border_color(look.palette().border().opacity(BORDER_SHARE))
        .bg(sheen)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use gradient::{SpaceTheme, Turn};

    use crate::test_support::open;

    #[gpui::test]
    fn the_face_fills_six_tenths_and_hides_for_none(cx: &mut TestAppContext) {
        let editor = open(cx, SpaceTheme::default());
        let knob = editor.window.debug_bounds("theme-knob").expect("a knob");
        let face = editor
            .window
            .debug_bounds("theme-knob-face")
            .expect("a face");
        let share = f32::from(face.size.width) / f32::from(knob.size.width);
        assert!((share - 0.6).abs() < 0.02, "{share}");
        let mut bare = SpaceTheme::default();
        bare.texture_mut().cycle(Turn::Previous);
        let editor = open(cx, bare);
        assert!(
            editor.window.debug_bounds("theme-knob-face").is_none(),
            "none"
        );
    }
}
