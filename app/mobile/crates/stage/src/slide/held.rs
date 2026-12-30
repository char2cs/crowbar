use crate::slide::track::Track;
use crate::slide::ways::Ways;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Held {
    pub(crate) track: Track,
    pub(crate) points: f32,
    pub(crate) travelled: f32,
}

impl Held {
    pub(crate) fn at(
        track: Track,
        position: f32,
    ) -> Self {
        Self {
            track,
            points: track.ways.points_at(track.pulled(position)),
            travelled: 0.0,
        }
    }

    pub(crate) fn position(&self) -> f32 {
        self.track.drawn(self.track.ways.position_at(self.points))
    }

    pub(crate) fn moved_to(
        self,
        travelled: f32,
    ) -> Self {
        Self {
            points: self.points + travelled - self.travelled,
            travelled,
            ..self
        }
    }

    pub(crate) fn measured_with(
        self,
        ways: Ways,
    ) -> Self {
        let track = Track { ways, ..self.track };
        let pulled = self.track.ways.position_at(self.points);
        Self {
            track,
            points: track.ways.points_at(pulled),
            ..self
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const WAYS: Ways = Ways {
        first: 100.0,
        second: 200.0,
        third: 400.0,
    };

    #[test]
    fn it_goes_as_far_as_the_finger_and_comes_back_the_same_way() {
        let track = Track::between((1.0, 2.0), WAYS);
        let mut held = Held::at(track, 1.5);
        let cases = [
            (50.0, 1.75),
            (100.0, 2.0),
            (900.0, 2.0),
            (50.0, 1.75),
            (-100.0, 1.0),
        ];
        for (travelled, position) in cases {
            held = held.moved_to(travelled);
            let found = held.position();
            assert!((found - position).abs() < 1e-5, "{found} at {travelled}");
        }
    }

    #[test]
    fn it_stays_where_it_is_when_the_way_becomes_longer() {
        let track = Track::between((0.0, 2.0), WAYS);
        let held = Held::at(track, 0.5).moved_to(100.0);
        let longer = held.measured_with(Ways::alike(500.0));
        assert!((longer.position() - held.position()).abs() < 1e-5);
        let moved = longer.moved_to(150.0).position() - held.position();
        assert!((moved - 0.1).abs() < 1e-5, "{moved}");
    }
}
