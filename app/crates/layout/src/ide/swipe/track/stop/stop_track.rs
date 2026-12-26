use crate::ide::swipe::track::stop::ide_stop::IdeStop;
use crate::layout::tree::edge::Edge;
use crate::layout::tree::geometry::rect::Rect;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StopTrack {
    stops: Vec<IdeStop>,
    start: usize,
    toward: Edge,
}

impl StopTrack {
    #[must_use]
    pub fn along(
        from: IdeStop,
        toward: Edge,
        area: Rect,
    ) -> Self {
        let (from, behind, ahead) = line(from, toward);
        let fits = |stop: &IdeStop| match stop {
            IdeStop::Dock(edge) => IdeStop::can_dock(*edge, area),
            IdeStop::Closed(_) | IdeStop::Full => true,
        };
        let mut stops: Vec<IdeStop> = behind.into_iter().filter(fits).rev().collect();
        let start = stops.len();
        stops.push(from);
        stops.extend(ahead.into_iter().filter(fits));
        Self {
            stops,
            start,
            toward,
        }
    }

    #[must_use]
    pub fn stops(&self) -> &[IdeStop] {
        &self.stops
    }

    #[must_use]
    pub fn start(&self) -> usize {
        self.start
    }

    pub(crate) fn past_split(mut self) -> Self {
        let next = self.start + 1;
        let closed = matches!(self.stop(self.start), IdeStop::Closed(_));
        if closed && matches!(self.stop(next), IdeStop::Dock(_)) {
            self.stops.remove(next);
        }
        self
    }

    pub(crate) fn stop(
        &self,
        index: usize,
    ) -> IdeStop {
        let last = self.stops.len().saturating_sub(1);
        let found = self.stops.get(index.min(last));
        found.copied().unwrap_or(IdeStop::Full)
    }

    #[must_use]
    pub fn between(
        &self,
        segment: usize,
    ) -> (IdeStop, IdeStop, Edge) {
        let (lower, upper) = (self.stop(segment), self.stop(segment + 1));
        let edge = lower.edge().or_else(|| upper.edge());
        (lower, upper, edge.unwrap_or(self.toward))
    }

    pub(crate) fn resting(
        &self,
        index: usize,
    ) -> (IdeStop, Edge) {
        let stop = self.stop(index);
        let neighbouring = || self.between(index.saturating_sub(1)).2;
        (stop, stop.edge().unwrap_or_else(neighbouring))
    }
}

type Line = (IdeStop, Vec<IdeStop>, Vec<IdeStop>);

fn line(
    from: IdeStop,
    toward: Edge,
) -> Line {
    use IdeStop::{Closed, Dock, Full};
    let across = toward.opposite();
    match from {
        Closed(_) => {
            let ahead = vec![Dock(across), Full, Dock(toward), Closed(toward)];
            (Closed(across), Vec::new(), ahead)
        },
        Full => {
            let behind = vec![Dock(across), Closed(across)];
            (from, behind, vec![Dock(toward), Closed(toward)])
        },
        Dock(edge) if edge == toward => {
            let far = edge.opposite();
            (from, vec![Full, Dock(far), Closed(far)], vec![Closed(edge)])
        },
        Dock(edge) => {
            let behind = (edge == across).then_some(Closed(edge));
            let ahead = vec![Full, Dock(toward), Closed(toward)];
            (from, behind.into_iter().collect(), ahead)
        },
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use IdeStop::{Closed, Dock, Full};

    const L: Edge = Edge::Left;
    const R: Edge = Edge::Right;
    const T: Edge = Edge::Top;
    const B: Edge = Edge::Bottom;

    fn area(
        width: f32,
        height: f32,
    ) -> Rect {
        Rect {
            x: 0.0,
            y: 0.0,
            width,
            height,
        }
    }

    type Case = (IdeStop, Edge, (f32, f32), &'static [IdeStop], usize);

    const ROOMY: (f32, f32) = (1206.0, 806.0);
    const NARROW: (f32, f32) = (600.0, 806.0);
    const SHORT: (f32, f32) = (1206.0, 400.0);

    const CASES: &[Case] = &[
        (
            Closed(L),
            R,
            ROOMY,
            &[Closed(L), Dock(L), Full, Dock(R), Closed(R)],
            0,
        ),
        (
            Closed(R),
            R,
            ROOMY,
            &[Closed(L), Dock(L), Full, Dock(R), Closed(R)],
            0,
        ),
        (
            Full,
            T,
            ROOMY,
            &[Closed(B), Dock(B), Full, Dock(T), Closed(T)],
            2,
        ),
        (
            Dock(B),
            B,
            ROOMY,
            &[Closed(T), Dock(T), Full, Dock(B), Closed(B)],
            3,
        ),
        (
            Dock(B),
            T,
            ROOMY,
            &[Closed(B), Dock(B), Full, Dock(T), Closed(T)],
            1,
        ),
        (Dock(R), T, ROOMY, &[Dock(R), Full, Dock(T), Closed(T)], 0),
        (Closed(L), R, NARROW, &[Closed(L), Full, Closed(R)], 0),
        (Full, B, SHORT, &[Closed(T), Full, Closed(B)], 1),
    ];

    #[test]
    fn a_track_from_each_start_lists_these_stops() {
        for (from, toward, (width, height), stops, start) in CASES {
            let track = StopTrack::along(*from, *toward, area(*width, *height));
            let seen = (track.stops(), track.start());
            assert_eq!(seen, (*stops, *start), "{from:?} toward {toward:?}");
        }
    }

    #[test]
    fn a_full_stop_takes_the_edge_of_the_stop_beside_it() {
        let cases = [
            (Closed(L), 1, (Dock(L), L)),
            (Closed(L), 2, (Full, L)),
            (Full, 0, (Closed(L), L)),
        ];
        for (from, index, expected) in cases {
            let track = StopTrack::along(from, R, area(ROOMY.0, ROOMY.1));
            assert_eq!(track.resting(index), expected, "{from:?} {index}");
        }
        let narrow = StopTrack::along(Closed(L), R, area(NARROW.0, NARROW.1));
        assert_eq!(narrow.resting(1), (Full, L), "beside a closed stop");
    }
}
