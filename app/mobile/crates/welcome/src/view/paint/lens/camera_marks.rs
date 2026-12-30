use gpui::{
    AnyElement, Div, Hsla, IntoElement as _, ParentElement as _, Rgba, Styled as _, div, px, rgb,
};

use crate::view::camera::ink::ink;

const GROUND: u32 = 0x0014_1413;
const ARM: f32 = 38.0;
const ROUND: f32 = 18.0;
const STROKE: f32 = 3.5;

pub(crate) fn ground() -> Hsla {
    rgb(GROUND).into()
}

fn color_of(lock: f32) -> Hsla {
    let ink = ink(lock);
    let color = Rgba {
        r: ink.red,
        g: ink.green,
        b: ink.blue,
        a: ink.alpha,
    };
    color.into()
}

pub(crate) fn camera_marks(
    side: f32,
    lock: f32,
) -> AnyElement {
    let (line, round) = (px(STROKE), px(ROUND));
    let arm = || -> Div { div().absolute().size(px(ARM)).border_color(color_of(lock)) };
    let above = arm().top_0().border_t(line);
    let below = arm().bottom_0().border_b(line);
    let square = div()
        .relative()
        .size(px(side))
        .child(above.left_0().border_l(line).rounded_tl(round))
        .child(below.right_0().border_r(line).rounded_br(round))
        .child(
            arm()
                .top_0()
                .right_0()
                .border_t(line)
                .border_r(line)
                .rounded_tr(round),
        )
        .child(
            arm()
                .bottom_0()
                .left_0()
                .border_b(line)
                .border_l(line)
                .rounded_bl(round),
        );
    let middle = div().absolute().inset_0().flex().items_center();
    middle.justify_center().child(square).into_any_element()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_marks_turn_green_on_a_code() {
        assert_eq!(color_of(0.0), gpui::white());
        assert!(color_of(1.0).s > color_of(0.5).s * 0.5);
        assert_ne!(color_of(1.0), gpui::white());
    }
}
