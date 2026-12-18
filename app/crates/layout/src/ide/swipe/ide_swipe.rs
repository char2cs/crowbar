use crate::ide::swipe::facts::guard::Guard;
use crate::ide::swipe::frame::ide_drawn::IdeDrawn;
use crate::ide::swipe::frame::ide_frame::IdeFrame;
use crate::ide::swipe::frame::settled::Settled;
use crate::ide::swipe::gesture::gate::claim::Claim;
use crate::ide::swipe::track::stop::ide_stop::IdeStop;
use crate::ide::swipe::track::stop::stop_track::StopTrack;
use crate::ide::swipe::track::swipe_travel::SwipeTravel;
use crate::ide::swipe::track::trail::drawn_point::DrawnPoint;
use crate::ide::swipe::track::trail::finger_trail::FingerTrail;
use crate::ide::swipe::track::trail::track_point::TrackPoint;
use crate::layout::tree::edge::Edge;
use crate::layout::tree::geometry::rect::Rect;

const CATCH_BLEND: f32 = 120.0;

#[derive(Debug, Clone)]
pub struct IdeSwipe {
    travel: SwipeTravel,
    trail: FingerTrail,
    guard: Guard,
    docking: (Rect, f32),
    caught: Option<(IdeFrame, IdeFrame, f32)>,
    left: Option<Edge>,
}

impl IdeSwipe {
    #[must_use]
    pub fn begin(
        claim: Claim,
        from: IdeStop,
        area: Rect,
        chat_share: f32,
    ) -> Self {
        let track = StopTrack::along(from, claim.toward, area);
        Self {
            travel: SwipeTravel::over(&track, claim.axis, area, chat_share),
            trail: claim.travel,
            guard: claim.guard,
            docking: (area, chat_share),
            caught: None,
            left: None,
        }
    }

    #[must_use]
    pub fn reopening_filled(mut self) -> Self {
        let track = self.travel.track().clone().past_split();
        let (area, chat_share) = self.docking;
        self.travel = SwipeTravel::over(&track, self.travel.axis(), area, chat_share);
        self
    }

    #[must_use]
    pub fn catching(
        mut self,
        drawn: IdeDrawn,
    ) -> Self {
        let lead = self.trail.travelled();
        let enters = self.travel.track().stops().get(self.travel.track().start());
        let enters = enters.and_then(|stop| match stop {
            IdeStop::Closed(edge) => Some(*edge),
            IdeStop::Dock(_) | IdeStop::Full => None,
        });
        self.left = drawn
            .leaving
            .filter(|old| enters.is_some_and(|new| new != *old));
        let on_track = drawn.point.filter(|_| self.left.is_none());
        if let Some(caught) = on_track.and_then(|point| self.travel.caught(point, lead)) {
            self.travel = caught;
        }
        let since = self.tracked(lead).0;
        let mut frame = drawn.frame;
        if self.left.is_some() {
            frame.card = since.card;
        }
        self.caught = Some((frame, since, lead));
        self
    }

    pub fn advance(
        &mut self,
        delta: f32,
        at: f64,
    ) {
        self.trail.advance(delta, at);
    }

    #[must_use]
    pub fn drawn(&self) -> IdeDrawn {
        let travelled = self.trail.travelled();
        let (base, point) = self.tracked(travelled);
        let nudge = self.nudge(travelled);
        let (frame, point) = match nudge {
            Some((drawn, since, weight)) => {
                (base.nudged((&drawn, &since), weight, self.docking.0), None)
            },
            None => (base, Some(point)),
        };
        IdeDrawn {
            frame,
            point,
            leaving: self.left,
        }
    }

    #[must_use]
    pub fn release(
        &self,
        at: f64,
    ) -> Settled {
        Settled::lifted(&self.travel, &self.trail, self.guard, at)
    }

    #[must_use]
    pub fn abort(&self) -> Settled {
        Settled::back(&self.travel)
    }

    fn tracked(
        &self,
        travelled: f32,
    ) -> (IdeFrame, DrawnPoint) {
        let TrackPoint { segment, k } = self.travel.place(travelled);
        let (from, to, edge) = self.travel.track().between(segment);
        let (area, chat_share) = self.docking;
        let [lower, upper] = [from, to].map(|stop| IdeFrame::of(stop, edge, area, chat_share));
        (lower.mix(&upper, k), DrawnPoint { from, to, k })
    }

    fn nudge(
        &self,
        travelled: f32,
    ) -> Option<(IdeFrame, IdeFrame, f32)> {
        let (drawn, since, lead) = self.caught?;
        let weight = 1.0 - (travelled - lead).abs() / CATCH_BLEND;
        (weight > 0.0 && drawn != since).then_some((drawn, since, weight))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use IdeStop::{Closed, Dock, Full};

    const L: Edge = Edge::Left;
    const R: Edge = Edge::Right;

    const AREA: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 1206.0,
        height: 806.0,
    };

    fn claim(
        toward: Edge,
        travelled: f32,
    ) -> Claim {
        let mut travel = FingerTrail::default();
        travel.advance(travelled, 1.0);
        Claim {
            axis: toward.axis(),
            toward,
            guard: Guard::Free,
            travel,
            lifted: None,
        }
    }

    fn swipe(
        from: IdeStop,
        toward: Edge,
        travelled: f32,
    ) -> IdeSwipe {
        IdeSwipe::begin(claim(toward, travelled), from, AREA, 0.5)
    }

    fn stop(
        stop: IdeStop,
        edge: Edge,
    ) -> IdeFrame {
        IdeFrame::of(stop, edge, AREA, 0.5)
    }

    fn near(
        a: IdeFrame,
        b: IdeFrame,
    ) -> bool {
        let sides = |r: Rect| [r.x, r.y, r.width, r.height];
        let values = |f: IdeFrame| {
            let rects = [f.card, f.chat, f.chat_shown].map(sides).concat();
            rects.into_iter().chain([f.chat_opacity])
        };
        values(a).zip(values(b)).all(|(a, b)| (a - b).abs() < 0.01)
    }

    #[test]
    fn the_frame_is_the_track_point_under_the_travel_so_far() {
        let mut swipe = swipe(Closed(R), L, 75.0);
        let (closed, docked) = (stop(Closed(R), R), stop(Dock(R), R));
        let travelled = swipe.drawn();
        assert!(
            near(travelled.frame, closed.mix(&docked, 0.1)),
            "{travelled:?}"
        );
        swipe.advance(300.0, 1.01);
        let drawn = swipe.drawn();
        assert!(near(drawn.frame, closed.mix(&docked, 0.5)), "{drawn:?}");
        let point = drawn.point.expect("on its track");
        assert_eq!(
            (point.from, point.to, drawn.leaving),
            (Closed(R), Dock(R), None)
        );
        assert!((point.k - 0.5).abs() < 1e-4, "{point:?}");
        swipe.advance(-300.0, 1.02);
        assert_eq!(
            swipe.drawn(),
            travelled,
            "the same travel draws the same frame"
        );
    }

    fn gliding(
        (from, to): (IdeStop, IdeStop),
        k: f32,
        leaving: Option<Edge>,
    ) -> IdeDrawn {
        let point = DrawnPoint { from, to, k };
        let [lower, upper] = [from, to].map(|at| stop(at, R));
        IdeDrawn {
            frame: lower.mix(&upper, k),
            point: Some(point),
            leaving,
        }
    }

    #[test]
    fn a_release_settles_where_the_travel_rules_and_an_abort_goes_back() {
        let cases = [(400.0, (Dock(R), R)), (100.0, (Closed(R), R))];
        for (dist, expected) in cases {
            let mut swipe = swipe(Closed(R), L, 20.0);
            swipe.advance(dist, 1.01);
            let settled = swipe.release(1.5);
            assert_eq!((settled.form, settled.edge), expected, "{dist}");
            assert_eq!(swipe.abort().form, Closed(R), "{dist}");
        }
    }

    #[test]
    fn a_caught_card_starts_where_it_is_drawn_and_never_jumps() {
        let moving = gliding((Closed(R), Dock(R)), 0.6, None);
        let mut caught = swipe(Dock(R), L, 20.0).catching(moving);
        let first = caught.drawn();
        assert!(near(first.frame, moving.frame), "{first:?}");
        caught.advance(75.0, 1.01);
        let further = caught.drawn();
        let expected = gliding((Closed(R), Dock(R)), 0.7, None).frame;
        assert!(near(further.frame, expected), "{further:?}");
        assert!(further.point.is_some(), "still on the track");
    }

    #[test]
    fn a_card_caught_off_the_new_track_blends_in_by_finger_travel_alone() {
        let drawn = stop(Dock(L), L).mix(&stop(Dock(R), R), 0.5);
        let moving = IdeDrawn {
            frame: drawn,
            point: None,
            leaving: None,
        };
        let mut caught = swipe(Dock(R), Edge::Top, 20.0).catching(moving);
        assert!(near(caught.drawn().frame, drawn), "{:?}", caught.drawn());
        assert_eq!(caught.drawn().point, None);
        let mut last = drawn.card.x;
        for step in 1..=12_u8 {
            caught.advance(10.0, 1.0 + f64::from(step) / 100.0);
            let next = caught.drawn().frame.card.x;
            assert!((next - last).abs() < 60.0, "{step}: {last} then {next}");
            last = next;
        }
        let plain = swipe(Dock(R), Edge::Top, 140.0).drawn();
        assert!(near(caught.drawn().frame, plain.frame), "the fingers alone");
        assert!(caught.drawn().point.is_some());
        caught.advance(-120.0, 1.2);
        assert!(near(caught.drawn().frame, drawn), "and back again");
    }

    #[test]
    fn a_card_caught_closing_by_another_edge_enters_anew_and_leaves_the_old_one_behind() {
        let closing = gliding((Dock(R), Closed(R)), 0.5, Some(R));
        let drawn = swipe(Closed(R), R, 20.0).catching(closing).drawn();
        assert_eq!(drawn.leaving, Some(R), "swiped toward it, so from the left");
        let fresh = swipe(Closed(L), R, 20.0).drawn();
        assert_eq!(drawn.frame.card, fresh.frame.card, "from its own edge");
        assert_eq!(drawn.frame.chat, closing.frame.chat, "the chat stays put");
        let same = swipe(Closed(R), L, 20.0).catching(closing).drawn();
        assert_eq!(same.leaving, None, "the same edge only turns round");
        assert!(near(same.frame, closing.frame), "{same:?}");
    }

    #[test]
    fn a_full_shell_keeps_the_room_of_the_edge_it_moves_between() {
        let mut swipe = swipe(Full, R, 0.0);
        swipe.advance(1.0, 1.01);
        let seen = swipe.drawn().frame;
        assert_eq!(seen.chat, stop(Dock(R), R).chat, "{seen:?}");
    }
}
