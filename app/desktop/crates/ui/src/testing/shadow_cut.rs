use gpui::{Bounds, Pixels, Point, ScaledPixels, Size, Window, px};

#[must_use]
pub fn shadow_cuts(window: &Window) -> Vec<Pixels> {
    let scale = window.scale_factor();
    let screen = window.viewport_size().scale(scale);
    let shadows = window.rendered_scene().shadows.iter();
    let cut = |reach, mask| px(cut((reach, mask), screen).as_f32() / scale);
    shadows
        .map(|shadow| cut(shadow.bounds, shadow.content_mask.bounds))
        .collect()
}

fn cut(
    (reach, mask): (Bounds<ScaledPixels>, Bounds<ScaledPixels>),
    screen: Size<ScaledPixels>,
) -> ScaledPixels {
    let reach = reach.intersect(&Bounds::new(Point::default(), screen));
    let above = mask.top() - reach.top();
    let below = reach.bottom() - mask.bottom();
    above.max(below).max(ScaledPixels::default())
}

#[cfg(test)]
mod tests {
    use gpui::{ParentElement as _, Styled as _, TestAppContext, div};

    use super::*;
    use crate::shadow;
    use crate::testing::test_support::probe::open;

    fn cuts(
        cx: &mut TestAppContext,
        room: f32,
    ) -> Vec<Pixels> {
        let shown = open(cx, move |_, _| {
            let card = div().size(px(40.0)).shadow(shadow::xs(0.5));
            let around = div().absolute().top(px(60.0)).p(px(room));
            div().child(around.overflow_hidden().child(card))
        });
        shown.update(|window, _| shadow_cuts(window))
    }

    #[gpui::test]
    fn a_shadow_is_cut_by_as_much_as_it_has_no_room_for(cx: &mut TestAppContext) {
        for (room, want) in [(0.0, 7.0), (4.0, 3.0), (7.0, 0.0), (20.0, 0.0)] {
            assert_eq!(cuts(cx, room), [px(want)], "{room}");
        }
    }
}
