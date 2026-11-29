use std::time::{Duration, Instant};

use ui::{CubicBezier, Easing, Glide, Motion, Pose, SPRING};

const FILL: Duration = Duration::from_millis(200);
const REVEAL: Duration = Duration::from_millis(360);
const INK_IN: Duration = Duration::from_millis(320);
const INK_OUT: Duration = Duration::from_millis(160);

const HELD_EASE: Easing = Easing::Samples(&[
    0.0, 0.0, 0.0, 0.0, 0.0, 0.071, 0.221, 0.409, 0.576, 0.706, 0.802, 0.874, 0.925, 0.960, 0.983,
    0.996, 1.0,
]);

#[derive(Debug, Clone, Copy)]
pub(super) struct ChipMotion {
    pub(super) hovered: Pose,
    fill: Glide,
    name: Glide,
    ink: Glide,
    shade: Glide,
}

impl ChipMotion {
    pub(super) fn resting((chosen, shade): (Pose, f32)) -> Self {
        let at = share(chosen);
        Self {
            hovered: Pose::Off,
            fill: Glide::resting(at, FILL, CubicBezier::EASE),
            name: Glide::resting(at, REVEAL, SPRING),
            ink: ink_towards(chosen, at),
            shade: Glide::resting(shade, FILL, CubicBezier::EASE),
        }
    }

    pub(super) fn aim(
        &mut self,
        (chosen, shade): (Pose, f32),
        (now, motion): (Instant, Motion),
    ) {
        let lit = chosen == Pose::On || self.hovered == Pose::On;
        self.fill.go_to(share(Pose::from(lit)), now, motion);
        self.shade.go_to(shade, now, motion);
        let target = share(chosen);
        if (self.name.target() - target).abs() < f32::EPSILON {
            return;
        }
        self.name.go_to(target, now, motion);
        self.ink = ink_towards(chosen, self.ink.value(now, motion));
        self.ink.go_to(target, now, motion);
    }

    pub(super) fn is_running(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        [self.fill, self.name, self.ink, self.shade]
            .iter()
            .any(|glide| glide.is_running(now, motion))
    }

    pub(super) fn fill(
        &self,
        (now, motion): (Instant, Motion),
    ) -> f32 {
        self.fill.value(now, motion)
    }

    pub(super) fn name(
        &self,
        (now, motion): (Instant, Motion),
    ) -> f32 {
        self.name.value(now, motion)
    }

    pub(super) fn ink(
        &self,
        (now, motion): (Instant, Motion),
    ) -> f32 {
        self.ink.value(now, motion)
    }

    pub(super) fn shade(
        &self,
        (now, motion): (Instant, Motion),
    ) -> f32 {
        self.shade.value(now, motion)
    }
}

fn share(chosen: Pose) -> f32 {
    f32::from(u8::from(chosen == Pose::On))
}

fn ink_towards(
    chosen: Pose,
    from: f32,
) -> Glide {
    match chosen {
        Pose::On => Glide::resting(from, INK_IN, HELD_EASE),
        Pose::Off => Glide::resting(from, INK_OUT, CubicBezier::EASE),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (Pose, u64, (bool, bool));

    fn after(
        chosen: Pose,
        millis: u64,
    ) -> (f32, f32) {
        let start = Instant::now();
        let from = match chosen {
            Pose::On => Pose::Off,
            Pose::Off => Pose::On,
        };
        let mut chip = ChipMotion::resting((from, 1.0));
        chip.aim((chosen, 1.0), (start, Motion::default()));
        let at = (start + Duration::from_millis(millis), Motion::default());
        (chip.name(at), chip.ink(at))
    }

    #[test]
    fn the_name_opens_at_once_and_its_ink_waits_while_closing_does_not() {
        const CASES: &[Case] = &[
            (Pose::On, 80, (true, false)),
            (Pose::On, 360, (true, true)),
            (Pose::Off, 80, (true, true)),
            (Pose::Off, 360, (false, false)),
        ];
        for &(chosen, millis, shown) in CASES {
            let (name, ink) = after(chosen, millis);
            assert_eq!((name > 0.0, ink > 0.0), shown, "{chosen:?} {millis}ms");
        }
    }
}
