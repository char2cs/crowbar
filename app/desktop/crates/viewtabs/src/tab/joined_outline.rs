use gpui::{Bounds, Path, PathBuilder, Pixels, Point, point, px};

pub(crate) const FLARE: f32 = 12.0;
const CORNER: f32 = 10.0;
const STEPS: usize = 8;

type Shape = (Bounds<Pixels>, (f32, f32));

pub(crate) type CachedOutline = Option<(Shape, Path)>;

type Step = (Point<Pixels>, Option<(f32, bool)>);

pub(crate) fn outline_in(
    cache: &mut CachedOutline,
    shape: Shape,
) -> Option<Path> {
    if let Some((_, path)) = cache.as_ref().filter(|(at, _)| *at == shape) {
        return Some(path.clone());
    }
    let path = joined_outline(shape)?;
    *cache = Some((shape, path.clone()));
    Some(path)
}

pub(crate) fn joined_outline(shape: Shape) -> Option<Path> {
    let [(start, _), rest @ ..] = steps(shape);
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

fn steps((frame, (left_merge, right_merge)): Shape) -> [Step; STEPS] {
    let width = f32::from(frame.size.width);
    let depth = f32::from(frame.size.height).max(CORNER);
    let flare_of = |merge: f32| (FLARE * (1.0 - merge.clamp(0.0, 1.0))).min(depth - CORNER);
    let (before, after) = (flare_of(left_merge), flare_of(right_merge));
    let at = |x: f32, y: f32| point(frame.origin.x + px(x), frame.origin.y + px(y));
    let arc = |radius: f32| (radius > 0.0).then_some((radius, false));
    let corner = Some((CORNER, true));
    [
        (at(-before, depth), None),
        (at(0.0, depth - before), arc(before)),
        (at(0.0, CORNER), None),
        (at(CORNER, 0.0), corner),
        (at(width - CORNER, 0.0), None),
        (at(width, CORNER), corner),
        (at(width, depth - after), None),
        (at(width + after, depth), arc(after)),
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
        Bounds::new(point(px(100.0), px(8.0)), size(px(200.0), px(36.0)))
    }

    fn reach(
        merge: (f32, f32),
        of: fn(Point<Pixels>) -> Pixels,
    ) -> (f32, f32) {
        let values = steps((body(), merge)).map(|(to, _)| f32::from(of(to)));
        let low = values.into_iter().fold(f32::MAX, f32::min);
        let high = values.into_iter().fold(f32::MIN, f32::max);
        (low, high)
    }

    #[test]
    fn the_joined_outline_flares_12px_past_the_body_and_reaches_the_row_bottom() {
        let (left, right) = reach((0.0, 0.0), |at| at.x);
        let (top, bottom) = reach((0.0, 0.0), |at| at.y);
        assert!((left - 88.0).abs() < 0.5, "left {left}");
        assert!((right - 312.0).abs() < 0.5, "right {right}");
        assert!((top - 8.0).abs() < 0.5, "top {top}");
        assert!((bottom - 44.0).abs() < 0.5, "bottom {bottom}");
        assert!(
            joined_outline((body(), (0.0, 0.0))).is_some(),
            "a path is built"
        );
    }

    #[test]
    fn a_merged_side_runs_straight_down_without_a_flare() {
        let cases = [
            ((1.0, 0.0), (100.0, 312.0)),
            ((0.0, 1.0), (88.0, 300.0)),
            ((0.5, 0.0), (94.0, 312.0)),
        ];
        for (merge, expected) in cases {
            assert_eq!(reach(merge, |at| at.x), expected, "{merge:?}");
            assert!(joined_outline((body(), merge)).is_some(), "{merge:?}");
        }
    }

    #[test]
    fn the_outline_is_rebuilt_only_when_the_body_moves() {
        let mut cache = None;
        let resting = (body(), (0.0, 0.0));
        assert!(outline_in(&mut cache, resting).is_some(), "built");
        let moved = Bounds::new(point(px(340.0), px(8.0)), body().size);
        let shapes = [
            (resting, "same body"),
            ((moved, (0.0, 0.0)), "moved body"),
            ((moved, (1.0, 0.0)), "merged side"),
        ];
        for (shape, name) in shapes {
            assert!(outline_in(&mut cache, shape).is_some(), "{name}");
            assert_eq!(cache.as_ref().map(|(held, _)| *held), Some(shape), "{name}");
        }
    }
}
