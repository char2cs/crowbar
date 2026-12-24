use objc2_core_foundation::{CFRetained, CGPoint, CGRect, CGSize};
use objc2_core_graphics::CGMutablePath;

use crate::macos::corners::continuous_corner::ContinuousCorner;

pub(crate) const CORNERS: usize = 4;

const HOLE_RADIUS: f64 = 8.0;
const STEPS: u8 = 16;

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct ClipShape {
    pub corners: [f64; CORNERS],
    pub hole: Option<[f64; CORNERS]>,
}

impl ClipShape {
    pub(crate) fn cuts(
        self,
        point: CGPoint,
    ) -> bool {
        self.hole.is_some_and(|hole| {
            let hole = rect_of(hole);
            let across = hole.origin.x..hole.origin.x + hole.size.width;
            let down = hole.origin.y..hole.origin.y + hole.size.height;
            across.contains(&point.x) && down.contains(&point.y)
        })
    }

    pub(crate) fn outline(
        self,
        size: CGSize,
    ) -> CFRetained<CGMutablePath> {
        let path = CGMutablePath::new();
        rounded(&path, CGRect::new(CGPoint::ZERO, size), self.corners);
        if let Some(hole) = self.hole {
            let bottom = [0.0, 0.0, HOLE_RADIUS, HOLE_RADIUS];
            rounded(&path, rect_of(hole), bottom);
        }
        path
    }
}

fn rect_of(frame: [f64; CORNERS]) -> CGRect {
    let [x, y, width, height] = frame;
    CGRect::new(CGPoint::new(x, y), CGSize::new(width, height))
}

fn rounded(
    path: &CGMutablePath,
    rect: CGRect,
    radii: [f64; CORNERS],
) {
    let (x, y) = (rect.origin.x, rect.origin.y);
    let (right, bottom) = (x + rect.size.width, y + rect.size.height);
    let room = rect.size.width.min(rect.size.height) / 2.0;
    let [top_left, top_right, bottom_right, bottom_left] =
        radii.map(|radius| ContinuousCorner::new(radius, room));
    let turns = || (0..=STEPS).map(|step| f64::from(step) / f64::from(STEPS));
    let top_right = turns().rev().map(move |turn| {
        let (side, end) = top_right.point(turn);
        (right - side, y + end)
    });
    let bottom_right = turns().map(move |turn| {
        let (side, end) = bottom_right.point(turn);
        (right - side, bottom - end)
    });
    let bottom_left = turns().rev().map(move |turn| {
        let (side, end) = bottom_left.point(turn);
        (x + side, bottom - end)
    });
    let last = turns().map(move |turn| {
        let (side, end) = top_left.point(turn);
        (x + side, y + end)
    });
    let outline = top_right.chain(bottom_right).chain(bottom_left).chain(last);
    move_to(path, (x + top_left.extent, y));
    outline.for_each(|to| line_to(path, to));
    CGMutablePath::close_subpath(Some(path));
}

#[expect(
    unsafe_code,
    reason = "CGPathMoveToPoint takes a nullable matrix pointer"
)]
fn move_to(
    path: &CGMutablePath,
    (x, y): (f64, f64),
) {
    // SAFETY: a null matrix means no transform.
    unsafe { CGMutablePath::move_to_point(Some(path), std::ptr::null(), x, y) };
}

#[expect(
    unsafe_code,
    reason = "CGPathAddLineToPoint takes a nullable matrix pointer"
)]
fn line_to(
    path: &CGMutablePath,
    (x, y): (f64, f64),
) {
    // SAFETY: a null matrix means no transform.
    unsafe { CGMutablePath::add_line_to_point(Some(path), std::ptr::null(), x, y) };
}

#[cfg(test)]
mod tests {
    use objc2_core_graphics::CGPath;

    use super::*;

    #[expect(
        unsafe_code,
        reason = "CGPathContainsPoint takes a nullable matrix pointer"
    )]
    fn shows(
        path: &CGMutablePath,
        (x, y): (f64, f64),
    ) -> bool {
        // SAFETY: a null matrix means no transform.
        unsafe { CGPath::contains_point(Some(path), std::ptr::null(), CGPoint::new(x, y), true) }
    }

    #[test]
    fn the_outline_leaves_out_the_rounded_corners_and_the_hole() {
        let shape = ClipShape {
            corners: [10.0, 0.0, 0.0, 10.0],
            hole: Some([60.0, 0.0, 70.0, 20.0]),
        };
        let path = shape.outline(CGSize::new(200.0, 100.0));
        let cases = [
            ("the middle", (100.0, 50.0), true),
            ("a rounded corner", (1.0, 1.0), false),
            ("a square corner", (199.0, 1.0), true),
            ("the bottom rounded corner", (1.0, 99.0), false),
            ("the hole", (90.0, 5.0), false),
            ("the hole's rounded corner", (61.0, 19.0), true),
        ];
        for (name, point, want) in cases {
            assert_eq!(shows(&path, point), want, "{name}");
        }
        assert!(shape.cuts(CGPoint::new(90.0, 5.0)), "the hole");
        assert!(!shape.cuts(CGPoint::new(90.0, 25.0)), "below it");
    }

    #[test]
    fn a_corner_starts_to_turn_before_its_radius_and_is_as_deep_as_the_arc() {
        let shape = ClipShape {
            corners: [10.0, 10.0, 10.0, 10.0],
            hole: None,
        };
        let path = shape.outline(CGSize::new(200.0, 100.0));
        for point in [(12.0, 0.01), (188.0, 0.01), (188.0, 99.99), (12.0, 99.99)] {
            assert!(!shows(&path, point), "already turning at {point:?}");
        }
        assert!(shows(&path, (16.0, 0.01)), "straight from there on");
        assert!(shows(&path, (3.1, 3.1)), "inside on the diagonal");
        assert!(!shows(&path, (2.8, 2.8)), "outside on the diagonal");
    }
}
