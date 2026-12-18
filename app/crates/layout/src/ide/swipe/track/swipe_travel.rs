use std::ops::ControlFlow;

use crate::ide::swipe::track::stop::ide_stop::IdeStop;
use crate::ide::swipe::track::stop::rubber_band::{banded, unbanded};
use crate::ide::swipe::track::stop::segment_run::run_of;
use crate::ide::swipe::track::stop::stop_track::StopTrack;
use crate::ide::swipe::track::trail::drawn_point::DrawnPoint;
use crate::ide::swipe::track::trail::track_point::TrackPoint;
use crate::layout::tree::axis::Axis;
use crate::layout::tree::geometry::rect::Rect;

const FINGER_PER_RUN: f32 = 1.25;
const SHORTEST_RUN: f32 = 60.0;
const STOP_REST: f32 = 130.0;

#[derive(Debug, Clone, PartialEq)]
pub struct SwipeTravel {
    track: StopTrack,
    axis: Axis,
    marks: Vec<f32>,
    anchor: f32,
    lead: f32,
}

impl SwipeTravel {
    #[must_use]
    pub fn over(
        track: &StopTrack,
        axis: Axis,
        area: Rect,
        chat_share: f32,
    ) -> Self {
        let mut mark = 0.0;
        let mut marks = vec![mark];
        for segment in 1..track.stops().len() {
            let run = run_of(track.between(segment - 1), axis, (area, chat_share));
            mark += run.max(SHORTEST_RUN) * FINGER_PER_RUN;
            marks.push(mark);
        }
        let anchor = marks.get(track.start()).copied().unwrap_or_default();
        Self {
            track: track.clone(),
            axis,
            marks,
            anchor,
            lead: 0.0,
        }
    }

    #[must_use]
    pub fn track(&self) -> &StopTrack {
        &self.track
    }

    pub(crate) fn axis(&self) -> Axis {
        self.axis
    }

    pub(crate) fn span(
        &self,
        segment: usize,
    ) -> f32 {
        self.mark(segment + 1) - self.mark(segment)
    }

    #[must_use]
    pub fn caught(
        &self,
        drawn: DrawnPoint,
        travelled: f32,
    ) -> Option<Self> {
        let (segment, k) = read_on(self.track.stops(), drawn)?;
        let shown = self.mark(segment) + k * self.span(segment);
        Some(Self {
            anchor: unbanded(shown, self.mark(self.marks.len())),
            lead: travelled,
            ..self.clone()
        })
    }

    #[must_use]
    pub fn place(
        &self,
        travelled: f32,
    ) -> TrackPoint {
        let at = self.held(travelled - self.lead);
        let segment = self.rests().take_while(|mark| at >= *mark).count();
        let k = (at - self.mark(segment)) / self.span(segment);
        TrackPoint {
            segment,
            k: banded(k),
        }
    }

    fn held(
        &self,
        moved: f32,
    ) -> f32 {
        let sign = moved.signum();
        let anchor = self.anchor;
        let beyond = self.rests().filter(|mark| (mark - anchor) * sign > 0.0);
        let mut beyond: Vec<f32> = beyond.collect();
        beyond.sort_by(|a, b| (a * sign).total_cmp(&(b * sign)));
        match beyond
            .into_iter()
            .try_fold((anchor, moved.abs()), past_stop)
        {
            ControlFlow::Break(at) => at,
            ControlFlow::Continue((at, left)) => at + sign * left,
        }
    }

    fn rests(&self) -> impl Iterator<Item = f32> {
        let inner = self.marks.len().saturating_sub(2);
        self.marks.iter().copied().skip(1).take(inner)
    }

    fn mark(
        &self,
        index: usize,
    ) -> f32 {
        let last = self.marks.len().saturating_sub(1);
        let found = self.marks.get(index.min(last));
        found.copied().unwrap_or_default()
    }
}

fn read_on(
    stops: &[IdeStop],
    drawn: DrawnPoint,
) -> Option<(usize, f32)> {
    let joining = |ends| stops.windows(2).position(|pair| pair == ends);
    if let Some(segment) = joining([drawn.from, drawn.to]) {
        return Some((segment, drawn.k));
    }
    joining([drawn.to, drawn.from]).map(|segment| (segment, 1.0 - drawn.k))
}

fn past_stop(
    (at, left): (f32, f32),
    stop: f32,
) -> ControlFlow<f32, (f32, f32)> {
    let run = (stop - at).abs();
    if left <= run {
        return ControlFlow::Break(at + (stop - at).signum() * left);
    }
    if left <= run + STOP_REST {
        return ControlFlow::Break(stop);
    }
    ControlFlow::Continue((stop, left - run - STOP_REST))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::ide::swipe::track::stop::ide_stop::IdeStop::{self, Closed, Dock, Full};
    use crate::ide::swipe::track::trail::drawn_point::DrawnPoint;
    use crate::layout::tree::edge::Edge;

    const L: Edge = Edge::Left;
    const R: Edge = Edge::Right;

    const ROOMY: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 1206.0,
        height: 806.0,
    };

    fn travel(
        from: IdeStop,
        toward: Edge,
        area: Rect,
    ) -> SwipeTravel {
        let track = StopTrack::along(from, toward, area);
        SwipeTravel::over(&track, toward.axis(), area, 0.5)
    }

    fn assert_at(
        travel: &SwipeTravel,
        dist: f32,
        (segment, k): (usize, f32),
    ) {
        let point = travel.place(dist);
        assert_eq!(point.segment, segment, "{dist}: {point:?}");
        assert!((point.k - k).abs() < 1e-4, "{dist}: {point:?}");
    }

    #[test]
    fn each_segment_asks_for_its_moving_edges_run_and_a_quarter_more() {
        let narrow = Rect {
            width: 600.0,
            ..ROOMY
        };
        let across = travel(Dock(R), Edge::Top, ROOMY);
        let cases = [
            (travel(Closed(L), R, ROOMY), 0, 750.0),
            (travel(Closed(L), R, ROOMY), 1, 747.5),
            (travel(Closed(Edge::Bottom), Edge::Top, ROOMY), 0, 500.0),
            (travel(Closed(Edge::Bottom), Edge::Top, ROOMY), 1, 497.5),
            (travel(Closed(L), R, narrow), 0, 750.0),
            (across, 0, 300.0),
        ];
        for (travel, segment, span) in cases {
            let span_seen = travel.span(segment);
            assert!((span_seen - span).abs() < 1e-3, "{segment}: {span_seen}");
        }
    }

    #[test]
    fn a_passed_stop_holds_130_px() {
        let forward = travel(Closed(L), R, ROOMY);
        let cases = [
            (0.0, (0, 0.0)),
            (375.0, (0, 0.5)),
            (750.0, (1, 0.0)),
            (879.0, (1, 0.0)),
            (880.0 + 74.75, (1, 0.1)),
            (750.0 + 130.0 + 747.5 + 100.0, (2, 0.0)),
        ];
        for (dist, expected) in cases {
            assert_at(&forward, dist, expected);
        }
        let backward = travel(Full, R, ROOMY);
        assert_at(&backward, -747.5 - 100.0, (1, 0.0));
        assert_at(&backward, -747.5 - 130.0 - 75.0, (0, 0.9));
    }

    #[test]
    fn past_either_end_the_card_gives_at_most_four_percent() {
        let travel = travel(Closed(L), R, ROOMY);
        let end = 2995.0 + 3.0 * 130.0;
        let cases = [
            (-75.0, (0, -0.015)),
            (-9000.0, (0, -0.04)),
            (end + 75.0, (3, 1.015)),
            (end + 9000.0, (3, 1.04)),
        ];
        for (dist, expected) in cases {
            assert_at(&travel, dist, expected);
        }
    }

    #[test]
    fn the_point_is_a_function_of_travel_alone_with_no_memory_of_the_way_there() {
        let travel = travel(Closed(L), R, ROOMY);
        let there: Vec<_> = [10.0, 900.0, 2000.0, 900.0, 10.0]
            .iter()
            .map(|dist| travel.place(*dist))
            .collect();
        let back: Vec<_> = there.iter().rev().copied().collect();
        assert_eq!(there, back, "the same travel draws the same point");
        let mut last = travel.place(0.0);
        for step in 1..=10_u8 {
            let next = travel.place(f32::from(step));
            assert!(next.k > last.k, "every point of travel moves: {step}");
            last = next;
        }
    }

    #[test]
    fn a_swipe_that_catches_a_glide_starts_where_the_card_is_drawn() {
        let travel = travel(Dock(L), R, ROOMY);
        let cases = [
            (Closed(L), Dock(L), 0.6, (0, 0.6)),
            (Dock(L), Closed(L), 0.4, (0, 0.6)),
            (Dock(L), Full, 0.5, (1, 0.5)),
            (Closed(L), Dock(L), -0.02, (0, -0.02)),
        ];
        for (from, to, k, drawn) in cases {
            let caught = travel.caught(DrawnPoint { from, to, k }, 20.0);
            let caught = caught.expect("on the track");
            assert_at(&caught, 20.0, drawn);
        }
        let moving = DrawnPoint {
            from: Closed(L),
            to: Dock(L),
            k: 0.6,
        };
        let caught = travel.caught(moving, 20.0).expect("on the track");
        assert_at(&caught, 95.0, (0, 0.7));
        assert_at(&caught, 20.0 + 300.0 + 100.0, (1, 0.0));
        let elsewhere = DrawnPoint {
            from: Full,
            to: Closed(L),
            k: 0.5,
        };
        assert_eq!(travel.caught(elsewhere, 0.0), None, "not this track");
    }
}
