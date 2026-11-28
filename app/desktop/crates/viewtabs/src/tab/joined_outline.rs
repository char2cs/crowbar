use gpui::{Bounds, Path, PathBuilder, Pixels, Point, point, px};

const FLARE: f32 = 12.0;
const CORNER: f32 = 10.0;
const DEPTH: f32 = 36.0;
const STEPS: usize = 8;

pub(crate) type CachedOutline = Option<(Bounds<Pixels>, Path)>;

type Step = (Point<Pixels>, Option<(f32, bool)>);

pub(crate) fn outline_in(
    cache: &mut CachedOutline,
    body: Bounds<Pixels>,
) -> Option<Path> {
    if let Some((_, path)) = cache.as_ref().filter(|(at, _)| *at == body) {
        return Some(path.clone());
    }
    let path = joined_outline(body)?;
    *cache = Some((body, path.clone()));
    Some(path)
}

pub(crate) fn joined_outline(body: Bounds<Pixels>) -> Option<Path> {
    let [(start, _), rest @ ..] = steps(body);
    let mut builder = PathBuilder::fill();
    builder.move_to(start);
    for step in rest {
        draw(&mut builder, step);
    }
    builder.close();
    builder
        .build()
        .inspect_err(|error| tracing::warn!(%error, "building a tab outline failed"))
        .ok()
}

fn steps(body: Bounds<Pixels>) -> [Step; STEPS] {
    let width = f32::from(body.size.width) + 2.0 * FLARE;
    let left = body.origin.x - px(FLARE);
    let at = |x: f32, y: f32| point(left + px(x), body.origin.y + px(y));
    let flare = Some((FLARE, false));
    let corner = Some((CORNER, true));
    let shoulder = FLARE + CORNER;
    [
        (at(0.0, DEPTH), None),
        (at(FLARE, DEPTH - FLARE), flare),
        (at(FLARE, CORNER), None),
        (at(shoulder, 0.0), corner),
        (at(width - shoulder, 0.0), None),
        (at(width - FLARE, CORNER), corner),
        (at(width - FLARE, DEPTH - FLARE), None),
        (at(width, DEPTH), flare),
    ]
}

fn draw(
    builder: &mut PathBuilder,
    (to, arc): Step,
) {
    let Some((radius, clockwise)) = arc else {
        builder.line_to(to);
        return;
    };
    let radii = point(px(radius), px(radius));
    builder.arc_to(radii, px(0.0), false, clockwise, to);
}

#[cfg(test)]
mod tests {
    use gpui::size;

    use super::*;

    fn body() -> Bounds<Pixels> {
        Bounds::new(point(px(100.0), px(8.0)), size(px(200.0), px(30.0)))
    }

    fn reach(of: fn(Point<Pixels>) -> Pixels) -> (f32, f32) {
        let values = steps(body()).map(|(to, _)| f32::from(of(to)));
        let low = values.into_iter().fold(f32::MAX, f32::min);
        let high = values.into_iter().fold(f32::MIN, f32::max);
        (low, high)
    }

    #[test]
    fn the_joined_outline_flares_12px_past_the_body_and_reaches_the_row_bottom() {
        let (left, right) = reach(|at| at.x);
        let (top, bottom) = reach(|at| at.y);
        assert!((left - 88.0).abs() < 0.5, "left {left}");
        assert!((right - 312.0).abs() < 0.5, "right {right}");
        assert!((top - 8.0).abs() < 0.5, "top {top}");
        assert!((bottom - 44.0).abs() < 0.5, "bottom {bottom}");
        assert!(joined_outline(body()).is_some(), "a path is built");
    }

    #[test]
    fn the_outline_is_rebuilt_only_when_the_body_moves() {
        let mut cache = None;
        assert!(outline_in(&mut cache, body()).is_some(), "built");
        let moved = Bounds::new(point(px(340.0), px(8.0)), body().size);
        for (at, name) in [(body(), "same body"), (moved, "moved body")] {
            assert!(outline_in(&mut cache, at).is_some(), "{name}");
            assert_eq!(cache.as_ref().map(|(held, _)| *held), Some(at), "{name}");
        }
    }
}
