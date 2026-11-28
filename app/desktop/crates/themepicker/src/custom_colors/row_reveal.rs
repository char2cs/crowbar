use std::time::{Duration, Instant};

use ui::{CubicBezier, Glide, Motion, Pose};

const FADE: Duration = Duration::from_millis(100);

#[derive(Debug, Default)]
pub(super) struct RowReveal {
    places: Vec<Glide>,
}

impl RowReveal {
    pub(super) fn turn(
        &mut self,
        place: usize,
        pose: Pose,
        (now, motion): (Instant, Motion),
    ) {
        let places = self.places.len().max(place + 1);
        let hidden = Glide::resting(0.0, FADE, CubicBezier::EASE);
        self.places.resize(places, hidden);
        let target = f32::from(u8::from(pose == Pose::On));
        self.places
            .iter_mut()
            .skip(place)
            .take(1)
            .for_each(|glide| glide.go_to(target, now, motion));
    }

    pub(super) fn keep(
        &mut self,
        rows: usize,
    ) {
        self.places.truncate(rows);
    }

    pub(super) fn shown(
        &self,
        place: usize,
        (now, motion): (Instant, Motion),
    ) -> f32 {
        let glide = self.places.get(place);
        glide.map_or(0.0, |glide| glide.value(now, motion))
    }

    pub(super) fn is_running(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.places
            .iter()
            .any(|glide| glide.is_running(now, motion))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_hovered_place_fades_in_over_100_ms_and_a_dropped_one_starts_hidden() {
        let (start, motion) = (Instant::now(), Motion::default());
        let mut reveal = RowReveal::default();
        reveal.turn(1, Pose::On, (start, motion));
        let halfway = (start + FADE / 2, motion);
        let part = reveal.shown(1, halfway);
        assert!(part > 0.0 && part < 1.0, "fading: {part}");
        assert!(reveal.is_running(halfway), "running");
        let later = (start + FADE, motion);
        assert!((reveal.shown(1, later) - 1.0).abs() < 1e-6, "shown");
        assert!(reveal.shown(0, later) <= 0.0, "the other place");
        reveal.keep(1);
        assert!(reveal.shown(1, later) <= 0.0, "dropped");
    }
}
