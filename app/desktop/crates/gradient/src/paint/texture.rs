mod error;
mod texture_kind;
mod tile;
mod turn;

pub use error::Error;
pub use texture_kind::TextureKind;
pub use tile::Tile;
pub use turn::Turn;

use serde::{Deserialize, Serialize};

use crate::color::rgb::byte;

const NOTCHES: f64 = 16.0;
const NOTCH_COUNT: u8 = 16;
const DEFAULT_STEP: u8 = 10;
const FULL_TURN: f64 = 360.0;
const QUARTER_TURN: f64 = 90.0;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct Texture {
    kind: TextureKind,
    step: u8,
}

impl Texture {
    pub const LAST_STEP: u8 = NOTCH_COUNT - 1;

    pub fn kind(self) -> TextureKind {
        self.kind
    }

    pub fn step(self) -> u8 {
        self.step
    }

    pub fn value(self) -> f64 {
        f64::from(self.step) / NOTCHES
    }

    pub fn opacity(self) -> f64 {
        self.value() * self.kind.alpha()
    }

    pub fn cycle(
        &mut self,
        turn: Turn,
    ) {
        let offset = match turn {
            Turn::Next => 1,
            Turn::Previous => TextureKind::ALL.len() - 1,
        };
        let mut kinds = TextureKind::ALL.into_iter().cycle();
        let next = kinds
            .by_ref()
            .skip_while(|kind| *kind != self.kind)
            .nth(offset);
        self.become_kind(next.unwrap_or_default());
    }

    pub fn become_kind(
        &mut self,
        kind: TextureKind,
    ) {
        self.kind = kind;
        self.step = match (self.kind, self.step) {
            (TextureKind::None, _) => 0,
            (_, 0) => DEFAULT_STEP,
            (_, step) => step,
        };
    }

    pub fn turn_to(
        &mut self,
        dx: f64,
        dy: f64,
    ) {
        let degrees = (dy.atan2(dx).to_degrees() + QUARTER_TURN).rem_euclid(FULL_TURN);
        self.step_to(byte(degrees / FULL_TURN * NOTCHES) % NOTCH_COUNT);
    }

    pub fn step_to(
        &mut self,
        step: u8,
    ) {
        self.step = step.min(Self::LAST_STEP);
        if self.step > 0 && self.kind == TextureKind::None {
            self.kind = TextureKind::Grain;
        }
    }

    #[must_use]
    pub(crate) fn sanitized(mut self) -> Self {
        self.step = self.step.min(Self::LAST_STEP);
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Notch = ((f64, f64), f64);
    type Revived = ((f64, f64), TextureKind);

    fn texture(
        kind: TextureKind,
        step: u8,
    ) -> Texture {
        Texture { kind, step }
    }

    #[test]
    fn turning_the_knob_snaps_to_sixteen_notches() {
        const CASES: &[Notch] = &[
            ((1.0, 0.0), 4.0),
            ((0.0, -1.0), 0.0),
            ((0.0, 1.0), 8.0),
            ((-1.0, 0.0), 12.0),
            ((-0.001, -1.0), 0.0),
            ((1.0, -1.0), 2.0),
            ((-1.0, 1.0), 10.0),
            ((0.0, 0.0), 4.0),
        ];
        for &((dx, dy), notch) in CASES {
            let mut turned = Texture::default();
            turned.turn_to(dx, dy);
            assert!(
                (turned.value() * 16.0 - notch).abs() < 1e-9,
                "({dx}, {dy}): {turned:?}"
            );
        }
    }

    #[test]
    fn turning_up_from_no_texture_brings_back_grain() {
        const CASES: &[Revived] = &[
            ((1.0, 0.0), TextureKind::Grain),
            ((0.0, -1.0), TextureKind::None),
        ];
        for &((dx, dy), kind) in CASES {
            let mut turned = texture(TextureKind::None, 0);
            turned.turn_to(dx, dy);
            assert_eq!(turned.kind(), kind, "({dx}, {dy})");
        }
    }

    #[test]
    fn a_step_is_kept_below_a_full_turn_and_brings_a_texture() {
        use TextureKind::{Denim, Grain, None};
        type Case = ((TextureKind, u8), u8, (TextureKind, u8));
        const CASES: &[Case] = &[
            ((Denim, 3), 9, (Denim, 9)),
            ((Denim, 3), 0, (Denim, 0)),
            ((Denim, 3), 40, (Denim, 15)),
            ((None, 0), 4, (Grain, 4)),
            ((None, 0), 0, (None, 0)),
        ];
        for &((kind, step), to, (after, landed)) in CASES {
            let mut stepped = texture(kind, step);
            stepped.step_to(to);
            assert_eq!((stepped.kind(), stepped.step()), (after, landed), "{to}");
        }
    }

    #[test]
    fn cycling_steps_through_the_textures() {
        use TextureKind::{Denim, Grain, None, Sand, Tweed};
        type Case = ((TextureKind, u8), Turn, (TextureKind, u8));
        const CASES: &[Case] = &[
            ((Grain, 0), Turn::Next, (Sand, 10)),
            ((Sand, 3), Turn::Next, (Denim, 3)),
            ((Tweed, 10), Turn::Next, (None, 0)),
            ((None, 0), Turn::Next, (Grain, 10)),
            ((None, 0), Turn::Previous, (Tweed, 10)),
            ((Grain, 3), Turn::Previous, (None, 0)),
        ];
        for &((from, step), turn, (kind, after)) in CASES {
            let mut cycled = texture(from, step);
            cycled.cycle(turn);
            assert_eq!(cycled, texture(kind, after), "{from:?} {step} {turn:?}");
        }
    }

    #[test]
    fn the_opacity_is_the_notch_times_the_texture_alpha() {
        let sand = texture(TextureKind::Sand, 8);
        assert!((sand.opacity() - 0.15).abs() < 1e-9, "{sand:?}");
        assert_eq!(sand.sanitized(), sand, "in range");
        assert_eq!(
            texture(TextureKind::Sand, 16).sanitized(),
            texture(TextureKind::Sand, 15),
            "clamped"
        );
    }
}
