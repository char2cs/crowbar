use crate::ide::swipe::facts::scroll_facts::ScrollFacts;
use crate::ide::swipe::facts::swipe_part::SwipePart;
use crate::ide::swipe::gesture::gate::claim::Claim;
use crate::ide::swipe::gesture::gate::ruling::Ruling;
use crate::ide::swipe::track::trail::finger_trail::FingerTrail;
use crate::layout::tree::axis::Axis;
use crate::layout::tree::edge::Edge;

#[derive(Debug, Clone)]
pub(crate) struct PendingTouch {
    pub(crate) serial: u64,
    part: SwipePart,
    across: FingerTrail,
    down: FingerTrail,
    scroll: (f32, f32),
    pub(crate) facts: Option<ScrollFacts>,
    pub(crate) lifted: Option<f64>,
}

const CLAIM_TRAVEL: f32 = 16.0;
const AXIS_LEAD: f32 = 1.3;

impl PendingTouch {
    pub(crate) fn opened(
        serial: u64,
        part: SwipePart,
    ) -> Self {
        Self {
            serial,
            part,
            across: FingerTrail::default(),
            down: FingerTrail::default(),
            scroll: (0.0, 0.0),
            facts: None,
            lifted: None,
        }
    }

    pub(crate) fn is_untouched(&self) -> bool {
        self.lifted.is_none() && self.across == FingerTrail::default()
    }

    pub(crate) fn track(
        &mut self,
        finger: (f32, f32),
        scroll: (f32, f32),
        at: f64,
    ) {
        self.across.advance(finger.0, at);
        self.down.advance(finger.1, at);
        self.scroll = (self.scroll.0 + scroll.0, self.scroll.1 + scroll.1);
    }

    pub(crate) fn heading(&self) -> Option<Edge> {
        let (x, y) = (self.across.travelled(), self.down.travelled());
        let sideways = x.abs() >= CLAIM_TRAVEL && x.abs() >= y.abs() * AXIS_LEAD;
        let upright = y.abs() >= CLAIM_TRAVEL && y.abs() >= x.abs() * AXIS_LEAD;
        if sideways {
            return Some(sided(x, (Edge::Left, Edge::Right)));
        }
        upright.then(|| sided(y, (Edge::Top, Edge::Bottom)))
    }

    pub(crate) fn ruling(&self) -> Ruling {
        let (Some(toward), Some(facts)) = (self.heading(), self.facts) else {
            return Ruling::Waiting;
        };
        let axis = toward.axis();
        let (trail, scroll) = match axis {
            Axis::Horizontal => (&self.across, self.scroll.0),
            Axis::Vertical => (&self.down, self.scroll.1),
        };
        let Some(guard) = facts.yields(self.part, axis, scroll) else {
            return Ruling::Passed;
        };
        Ruling::Claimed(Claim {
            axis,
            toward,
            guard,
            travel: trail.signed(along(toward, (1.0, 1.0))),
            lifted: self.lifted,
        })
    }
}

pub(crate) fn along(
    toward: Edge,
    (x, y): (f32, f32),
) -> f32 {
    match toward {
        Edge::Left => -x,
        Edge::Right => x,
        Edge::Top => -y,
        Edge::Bottom => y,
    }
}

fn sided(
    travelled: f32,
    (back, ahead): (Edge, Edge),
) -> Edge {
    if travelled < 0.0 {
        return back;
    }
    ahead
}

#[cfg(test)]
mod tests {
    use super::*;

    fn moved(finger: (f32, f32)) -> Option<Edge> {
        let mut touch = PendingTouch::opened(1, SwipePart::TabBar);
        touch.track(finger, finger, 1.0);
        touch.heading()
    }

    #[test]
    fn a_heading_needs_16_px_with_one_axis_leading_by_a_third() {
        let cases = [
            ((15.9, 0.0), None),
            ((16.0, 0.0), Some(Edge::Right)),
            ((-30.0, 20.0), Some(Edge::Left)),
            ((0.0, -16.0), Some(Edge::Top)),
            ((20.0, 26.0), Some(Edge::Bottom)),
            ((20.0, 25.9), None),
            ((40.0, 40.0), None),
        ];
        for (finger, expected) in cases {
            assert_eq!(moved(finger), expected, "{finger:?}");
        }
    }
}
