use gpui::{Bounds, IntoElement, Path, PathBuilder, Pixels, Styled, canvas, point, px};

use crate::look::Look;

const HIGH: f32 = 9.0;
const LONG: f32 = 20.0;
const MIDDLE: f32 = 4.5;
const SWING: f32 = 4.0;
const LINE: f32 = 1.6;
const INK: f32 = 0.26;

pub(super) fn wave(look: &Look) -> impl IntoElement + use<> {
    let (scale, ink) = (look.scale, look.ink().opacity(INK));
    let line = canvas(
        |_, _, _| {},
        move |bounds, (), window, _| {
            let line = drawn(bounds, scale).into_iter();
            line.for_each(|line| window.paint_path(line, ink));
        },
    );
    line.flex_1().h(look.points(HIGH))
}

type Spot = (f32, f32);
type Arc = (Spot, Spot);

fn drawn(
    bounds: Bounds<Pixels>,
    scale: f32,
) -> Option<Path> {
    let mut line = PathBuilder::stroke(px(LINE * scale));
    let points = points(f32::from(bounds.size.width) / scale);
    let on_page = |(x, y): (f32, f32)| bounds.origin + point(px(x * scale), px(y * scale));
    line.move_to(on_page((0.0, MIDDLE)));
    for (to, over) in points {
        line.curve_to(on_page(to), on_page(over));
    }
    line.build().ok()
}

fn points(width: f32) -> impl Iterator<Item = Arc> {
    let waves = (width / LONG).round().max(1.0);
    let half = width / waves / 2.0;
    let halves = (0_u16..).map(f32::from);
    let halves = halves.take_while(move |nth| *nth < 2.0 * waves);
    halves.map(move |nth| {
        let side = 1.0 - 2.0 * (nth % 2.0);
        let end = ((nth + 1.0) * half, MIDDLE);
        (end, ((nth + 0.5) * half, MIDDLE - side * SWING))
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_whole_waves_fill_the_line() {
        for (width, halves) in [(100.0, 10), (148.0, 14), (151.0, 16), (5.0, 2)] {
            let points: Vec<_> = points(width).collect();
            assert_eq!(points.len(), halves, "{width}");
            let end = points.last().map(|(end, _)| end.0);
            assert!(end.is_some_and(|end| (end - width).abs() < 0.01), "{end:?}");
            let swings = points.iter().map(|(_, over)| over.1);
            assert!(
                swings
                    .zip([0.5, 8.5])
                    .all(|(is, want)| (is - want).abs() < 0.01)
            );
        }
    }
}
