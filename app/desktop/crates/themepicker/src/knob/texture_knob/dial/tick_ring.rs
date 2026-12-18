use std::time::{Duration, Instant};

use ui::{CubicBezier, Glide, Motion};

pub(in super::super) const COUNT: usize = 16;
const TICKS: u8 = 16;
const TOP_OFFSET: u8 = 4;
const DIMMED: f32 = 0.4;
const FADE: Duration = Duration::from_millis(200);

#[derive(Debug)]
pub(in super::super) struct TickRing {
    shown: [Glide; COUNT],
}

impl TickRing {
    pub(in super::super) fn resting(value: f64) -> Self {
        let shown = std::array::from_fn(|index| {
            let index = u8::try_from(index).unwrap_or(TICKS);
            Glide::resting(opacity_of(index, value), FADE, CubicBezier::EASE)
        });
        Self { shown }
    }

    pub(in super::super) fn follow(
        &mut self,
        value: f64,
        (now, motion): (Instant, Motion),
    ) {
        for (index, glide) in (0..TICKS).zip(&mut self.shown) {
            glide.go_to(opacity_of(index, value), now, motion);
        }
    }

    pub(in super::super) fn shown(
        &self,
        (now, motion): (Instant, Motion),
    ) -> [f32; COUNT] {
        self.shown.map(|glide| glide.value(now, motion))
    }

    pub(in super::super) fn is_running(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.shown.iter().any(|glide| glide.is_running(now, motion))
    }
}

fn opacity_of(
    index: u8,
    value: f64,
) -> f32 {
    let from_top = (index + TOP_OFFSET) % TICKS;
    let lit = f64::from(from_top) / f64::from(TICKS) <= value;
    if lit {
        return 1.0;
    }
    DIMMED
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_ticks_light_clockwise_from_the_top() {
        const CASES: &[(f64, &[usize])] = &[
            (0.0, &[12]),
            (0.25, &[12, 13, 14, 15, 0]),
            (0.125, &[12, 13, 14]),
        ];
        let clock = (Instant::now(), Motion::default());
        for &(value, lit) in CASES {
            let shown = TickRing::resting(value).shown(clock);
            let found: Vec<usize> = (0..16).filter(|&index| shown[index] > 0.9).collect();
            let mut wanted = lit.to_vec();
            wanted.sort_unstable();
            assert_eq!(found, wanted, "{value}");
        }
    }

    #[test]
    fn a_tick_fades_over_200_ms() {
        let start = Instant::now();
        let mut ring = TickRing::resting(0.0);
        ring.follow(0.5, (start, Motion::default()));
        assert!(ring.is_running((start, Motion::default())), "fading");
        let later = (start + FADE, Motion::default());
        assert!(!ring.is_running(later), "done");
        assert!((ring.shown(later)[0] - 1.0).abs() < 1e-6, "lit");
    }
}
