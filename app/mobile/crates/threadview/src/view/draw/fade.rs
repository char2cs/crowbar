pub(crate) mod edge;
pub(crate) mod faded;
pub(crate) mod rows;
pub(crate) mod seen;
pub(super) mod strip;

use std::ops::Range;

use gpui::{Bounds, Pixels, Window, px};

use crate::view::draw::fade::edge::Edge;
use crate::view::draw::fade::strip::Strip;

const STEP: f32 = 2.0;
const WHOLE: f32 = 100_000.0;

type Frame = Bounds<Pixels>;

#[derive(Debug, Clone, Copy)]
pub(crate) struct Fade {
    pub(crate) edge: Edge,
    pub(crate) deep: f32,
}

pub(crate) const LIST: &[Fade] = &[Fade {
    edge: Edge::Bottom,
    deep: 26.0,
}];

impl Fade {
    pub(super) fn strips(
        self,
        bounds: Frame,
        window: &Window,
    ) -> Vec<Strip> {
        let steps = (0_u16..).map(|nth| f32::from(nth) * STEP);
        let steps = steps.take_while(|from| *from < self.deep);
        let strip = |from| self.strip(from, bounds, window);
        steps.map(strip).collect()
    }

    fn strip(
        self,
        from: f32,
        bounds: Frame,
        window: &Window,
    ) -> Strip {
        let frame = self.between((from, from + STEP), bounds, window);
        Strip {
            along: self.along(frame, bounds),
            share: ((from + STEP / 2.0) / self.deep).min(1.0),
            frame,
        }
    }

    pub(super) fn solid(
        self,
        bounds: Frame,
        window: &Window,
    ) -> Frame {
        self.between((self.deep, WHOLE), bounds, window)
    }

    fn between(
        self,
        (near, far): (f32, f32),
        bounds: Frame,
        window: &Window,
    ) -> Frame {
        let all = window.content_mask().bounds;
        let (mut from, mut to) = (all.origin, all.bottom_right());
        let inward = |edge: Pixels, by: f32| on_a_pixel(edge + px(by), window);
        match self.edge {
            Edge::Left => {
                from.x = inward(bounds.left(), near);
                to.x = inward(bounds.left(), far);
            },
            Edge::Right => {
                from.x = inward(bounds.right(), -far);
                to.x = inward(bounds.right(), -near);
            },
            Edge::Bottom => {
                from.y = inward(bounds.bottom(), -far);
                to.y = inward(bounds.bottom(), -near);
            },
        }
        Bounds::from_corners(from, to)
    }

    fn along(
        self,
        strip: Frame,
        bounds: Frame,
    ) -> Range<f32> {
        let (start, from, to) = match self.edge {
            Edge::Bottom => (bounds.top(), strip.top(), strip.bottom()),
            _ => (bounds.left(), strip.left(), strip.right()),
        };
        (from - start).into()..(to - start).into()
    }
}

fn on_a_pixel(
    at: Pixels,
    window: &Window,
) -> Pixels {
    let scale = window.scale_factor();
    px((f32::from(at) * scale).round() / scale)
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, VisualTestContext, div, point, size};

    use super::*;

    #[gpui::test]
    fn the_strips_lead_from_nothing_at_the_edge_to_the_whole(cx: &mut TestAppContext) {
        let cases = [
            (Edge::Left, 26.0, 13),
            (Edge::Right, 40.0, 20),
            (Edge::Bottom, 26.0, 13),
        ];
        let cx = cx.add_empty_window();
        for (edge, deep, count) in cases {
            assert_eq!(counted(cx, Fade { edge, deep }), count, "{edge:?}");
        }
    }

    fn counted(
        cx: &mut VisualTestContext,
        fade: Fade,
    ) -> usize {
        let frame = Bounds::new(point(px(10.0), px(20.0)), size(px(300.0), px(400.0)));
        let room = size(px(500.0), px(500.0));
        let mut count = 0;
        cx.draw(point(px(0.0), px(0.0)), room, |window, _| {
            count = led(fade, frame, window);
            div()
        });
        count
    }

    fn led(
        fade: Fade,
        frame: Frame,
        window: &Window,
    ) -> usize {
        let strips = fade.strips(frame, window);
        assert!(strips.is_sorted_by(|one, next| one.share < next.share));
        let solid = fade.solid(frame, window);
        assert!(strips.iter().all(|strip| !strip.frame.intersects(&solid)));
        strips.len()
    }
}
