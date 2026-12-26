mod placement;
mod wave_keys;
mod wave_path;
mod wave_pointer;
mod wave_stroke;
mod wave_view;

use gpui::{Bounds, FocusHandle, Pixels};
use gradient::Backing;

use crate::palette::look::narrow;

const STEP: f64 = 0.001;
const TENTHS: f64 = 10.0;
const INPUT_PADDING: f32 = 5.0;
const THUMB: [f32; 2] = [10.0, 40.0];
const THUMB_GROWTH: f32 = 15.0;

#[derive(Debug)]
pub(crate) struct OpacityWave {
    sliding: bool,
    ticked: Option<f64>,
    bounds: Bounds<Pixels>,
    focus: FocusHandle,
}

impl OpacityWave {
    pub(crate) fn new(
        focus: FocusHandle,
        ticked: Option<f64>,
    ) -> Self {
        Self {
            sliding: false,
            ticked,
            bounds: Bounds::default(),
            focus,
        }
    }

    pub(crate) fn ticked(&self) -> Option<f64> {
        self.ticked
    }

    pub(crate) fn is_held(&self) -> bool {
        self.sliding
    }

    fn ticks(
        &mut self,
        value: f64,
    ) -> bool {
        let tenth = (value * TENTHS).round();
        let last = self.ticked.replace(tenth);
        last.is_none_or(|last| (last - tenth).abs() > 0.5)
    }
}

fn progress(
    value: f64,
    backing: Backing,
) -> f32 {
    let floor = backing.opacity_floor();
    let share = (value - floor) / (backing.opacity_ceiling() - floor);
    narrow(share.clamp(0.0, 1.0))
}

fn thumb_size(progress: f32) -> [f32; 2] {
    THUMB.map(|side| side + progress * THUMB_GROWTH)
}

fn value_at(
    x: f32,
    shown: (f32, f32),
    backing: Backing,
) -> f64 {
    let (width, progress) = shown;
    let [thumb, _] = thumb_size(progress);
    let travel = width - 2.0 * INPUT_PADDING - thumb;
    let share = ((x - INPUT_PADDING - thumb / 2.0) / travel).clamp(0.0, 1.0);
    let floor = backing.opacity_floor();
    let ceiling = backing.opacity_ceiling();
    let steps = (f64::from(share) * (ceiling - floor) / STEP).round();
    (floor + steps * STEP).min(ceiling)
}

fn nudged(
    value: f64,
    steps: f64,
    backing: Backing,
) -> f64 {
    let floor = backing.opacity_floor();
    let from = ((value - floor) / STEP).round();
    (floor + (from + steps) * STEP).clamp(floor, backing.opacity_ceiling())
}

#[cfg(test)]
mod tests {
    use super::*;

    type Nudge = (f64, f64, Backing, f64);

    type Case = (f32, (f32, f32), Backing, f64);

    const CASES: &[Case] = &[
        (0.0, (247.0, 0.5), Backing::Opaque, 0.25),
        (247.0, (247.0, 0.5), Backing::Opaque, 0.8),
        (10.0, (247.0, 0.0), Backing::Translucent, 0.3),
        (123.5, (247.0, 0.5), Backing::Translucent, 0.55),
        (60.0, (247.0, 0.0), Backing::Opaque, 0.371),
    ];

    #[test]
    fn a_position_reads_as_a_value_on_the_step() {
        for &(x, shown, backing, value) in CASES {
            let found = value_at(x, shown, backing);
            assert!((found - value).abs() < 1e-9, "{x} {shown:?}: {found}");
        }
    }

    #[test]
    fn progress_and_thumb_run_from_floor_to_ceiling() {
        assert!(progress(0.25, Backing::Translucent) <= 0.0, "below");
        assert!(
            (progress(0.55, Backing::Translucent) - 0.5).abs() < 1e-6,
            "half"
        );
        assert!((progress(0.9, Backing::Opaque) - 1.0).abs() < 1e-6, "above");
        assert_eq!(thumb_size(0.0), [10.0, 40.0], "small");
        assert_eq!(thumb_size(1.0), [25.0, 55.0], "large");
    }

    #[test]
    fn a_nudge_moves_one_step_and_stops_at_the_ends() {
        const CASES: &[Nudge] = &[
            (0.5, 1.0, Backing::Opaque, 0.501),
            (0.5, -1.0, Backing::Opaque, 0.499),
            (0.25, -1.0, Backing::Opaque, 0.25),
            (0.8, 1.0, Backing::Opaque, 0.8),
            (0.3, -1.0, Backing::Translucent, 0.3),
        ];
        for &(value, steps, backing, next) in CASES {
            let found = nudged(value, steps, backing);
            assert!((found - next).abs() < 1e-9, "{value} {steps}: {found}");
        }
    }

    #[gpui::test]
    fn only_a_new_tenth_ticks(cx: &mut gpui::TestAppContext) {
        let mut wave = OpacityWave::new(cx.update(|cx| cx.focus_handle()), None);
        let heard = [0.5, 0.54, 0.56, 0.5].map(|value| wave.ticks(value));
        assert_eq!(heard, [true, false, true, true]);
    }
}
