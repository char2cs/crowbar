use std::time::Instant;

use layout::{DrawnPoint, IdeDrawn, IdeStop};
use ui::{Motion, Spring, SpringTuning};

use crate::layout_view::swipe::ide::ide_geometry::IdeGeometry;

const TUNING: SpringTuning = SpringTuning {
    stiffness: 520.0,
    damping: 50.0,
    mass: 1.0,
};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct IdeGlide {
    from: IdeDrawn,
    to: IdeStop,
    spring: Spring,
}

impl IdeGlide {
    pub(crate) fn released(
        release: (IdeDrawn, f32),
        geometry: &IdeGeometry,
        clock: (Instant, Motion),
    ) -> Option<Self> {
        let ((from, velocity), (now, motion)) = (release, clock);
        if from.frame.looks_like(&geometry.frame(geometry.stop)) {
            return None;
        }
        let mut spring = Spring::resting(0.0, TUNING);
        spring.release((1.0, velocity), now, motion);
        spring.is_running().then_some(Self {
            from,
            to: geometry.stop,
            spring,
        })
    }

    pub(crate) fn heading(&self) -> IdeStop {
        self.to
    }

    pub(crate) fn arrives_at(
        &self,
        stop: IdeStop,
    ) -> bool {
        let closed = |stop| matches!(stop, IdeStop::Closed(_));
        self.to == stop || closed(self.to) && closed(stop)
    }

    pub(crate) fn step(
        &mut self,
        now: Instant,
    ) -> bool {
        self.spring.step(now);
        self.spring.is_running()
    }

    pub(crate) fn drawn(
        &self,
        geometry: &IdeGeometry,
    ) -> IdeDrawn {
        let k = self.spring.value();
        let leaving = match self.to {
            IdeStop::Closed(edge) => Some(edge),
            IdeStop::Dock(_) | IdeStop::Full => None,
        };
        IdeDrawn {
            frame: self.from.frame.mix(&geometry.frame(self.to), k),
            point: self.from.point.and_then(|point| self.along(point, k)),
            leaving,
        }
    }

    fn along(
        &self,
        point: DrawnPoint,
        k: f32,
    ) -> Option<DrawnPoint> {
        if point.to == self.to {
            let k = point.k + (1.0 - point.k) * k;
            return Some(DrawnPoint { k, ..point });
        }
        let back = point.k * (1.0 - k);
        (point.from == self.to).then_some(DrawnPoint { k: back, ..point })
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use layout::{Edge, Rect};

    use super::*;

    const CLOSED: IdeStop = IdeStop::Closed(Edge::Right);
    const DOCK: IdeStop = IdeStop::Dock(Edge::Right);

    fn geometry(stop: IdeStop) -> IdeGeometry {
        let area = Rect {
            x: 0.0,
            y: 0.0,
            width: 1000.0,
            height: 700.0,
        };
        IdeGeometry {
            area,
            share: 0.5,
            edge: Edge::Right,
            stop,
        }
    }

    fn held(point: (IdeStop, IdeStop, f32)) -> IdeDrawn {
        let (from, to, k) = point;
        let at = geometry(to);
        IdeDrawn {
            frame: at.frame(from).mix(&at.frame(to), k),
            point: Some(DrawnPoint { from, to, k }),
            leaving: None,
        }
    }

    fn run_out(
        glide: &mut IdeGlide,
        now: Instant,
    ) {
        let mut late = now;
        for _ in 0..200 {
            late += Duration::from_millis(16);
            glide.step(late);
        }
    }

    #[test]
    fn a_glide_stays_a_point_of_the_stops_it_runs_between() {
        let cases = [
            ((CLOSED, DOCK, 0.5), DOCK, Some((0.5, 1.0)), None),
            (
                (CLOSED, DOCK, 0.5),
                CLOSED,
                Some((0.5, 0.0)),
                Some(Edge::Right),
            ),
            ((CLOSED, DOCK, 0.5), IdeStop::Full, None, None),
        ];
        let now = Instant::now();
        for (point, to, ends, leaving) in cases {
            let at = geometry(to);
            let release = (held(point), 0.0);
            let mut glide = IdeGlide::released(release, &at, (now, Motion::default()))
                .expect("somewhere to go");
            let first = glide.drawn(&at);
            assert!(
                first.frame.looks_like(&held(point).frame),
                "{to:?}: no jump"
            );
            assert_eq!((first.leaving, glide.heading()), (leaving, to));
            let seen = |drawn: IdeDrawn| drawn.point.map(|point| point.k);
            assert_eq!(seen(first), ends.map(|(start, _)| start), "{to:?}");
            run_out(&mut glide, now);
            assert_eq!(seen(glide.drawn(&at)), ends.map(|(_, end)| end), "{to:?}");
        }
    }

    #[test]
    fn nothing_glides_without_somewhere_to_go_or_with_motion_reduced() {
        let at = geometry(DOCK);
        let cases = [
            (held((CLOSED, DOCK, 1.0)), Motion::default()),
            (held((CLOSED, DOCK, 0.5)), Motion::reduced()),
        ];
        for (from, motion) in cases {
            let glide = IdeGlide::released((from, 2.0), &at, (Instant::now(), motion));
            assert_eq!(glide, None, "{motion:?}");
        }
    }
}
