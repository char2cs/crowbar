use gpui::{App, Bounds, Hsla, IntoElement, PaintQuad, Pixels, Styled as _, Window, canvas};

use crate::foundation::interaction::touch::fingertip::Fingertip;

pub fn touch_wash(
    color: Hsla,
    corners: Pixels,
) -> impl IntoElement {
    let wash = move |bounds: Bounds<Pixels>, (): (), window: &mut Window, cx: &mut App| {
        let wash = gpui::fill(bounds, color).corner_radii(corners);
        paint_where_touched(wash, window, cx);
    };
    canvas(|_, _, _| {}, wash).absolute().inset_0()
}

fn paint_where_touched(
    wash: PaintQuad,
    window: &mut Window,
    cx: &App,
) {
    if is_touched(wash.bounds, window, cx) {
        window.paint_quad(wash);
    }
}

fn is_touched(
    bounds: Bounds<Pixels>,
    window: &Window,
    cx: &App,
) -> bool {
    let seen = bounds.intersect(&window.content_mask().bounds);
    Fingertip::rests_at(cx).is_some_and(|at| seen.contains(&at))
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{
        Div, ParentElement as _, TestAppContext, TouchEvent, TouchId, TouchPhase,
        VisualTestContext, div, point, px, red,
    };

    use super::*;
    use crate::testing::test_support::probe::open;

    fn row() -> Div {
        let row = div().relative().size(px(44.0));
        row.child(Fingertip::feel())
            .child(touch_wash(red(), px(8.0)))
    }

    fn washed(
        cx: &mut VisualTestContext,
        y: f32,
    ) -> bool {
        cx.simulate_event(TouchEvent {
            id: TouchId(1),
            phase: TouchPhase::Started,
            position: point(px(10.0), px(y)),
            predicted_position: None,
            force: None,
        });
        cx.executor().advance_clock(Duration::from_secs(1));
        cx.run_until_parked();
        cx.update(|window, _| {
            let quads = window.painted_quads();
            quads
                .iter()
                .any(|quad| quad.background.as_solid() == Some(red()))
        })
    }

    #[gpui::test]
    fn only_the_row_under_the_finger_is_washed(cx: &mut TestAppContext) {
        for (y, want) in [(10.0, true), (60.0, false)] {
            let cx = open(cx, |_, _| row());
            assert_eq!(washed(cx, y), want, "{y}");
        }
    }
}
