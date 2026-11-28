use crate::display::toast::phase::Phase;
use crate::display::toast::toast_kind::ToastKind;
use crate::foundation::Keyframes;

pub(crate) fn shake_offset(
    kind: ToastKind,
    updates: u32,
    delta: f32,
) -> f32 {
    if kind != ToastKind::Error || updates == 0 {
        return 0.0;
    }
    Keyframes::TOAST_ERROR.sample(delta)
}

pub(crate) fn fade(
    phase: Phase,
    delta: f32,
) -> f32 {
    match phase {
        Phase::Shown => delta,
        Phase::Leaving => 1.0 - delta,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_updated_errors_shake() {
        type Case = (ToastKind, u32, f32, f32);
        const CASES: &[Case] = &[
            (ToastKind::Error, 0, 0.25, 0.0),
            (ToastKind::Error, 1, 0.25, -3.0),
            (ToastKind::Success, 1, 0.3, 0.0),
            (ToastKind::Info, 1, 0.3, 0.0),
        ];
        for &(kind, updates, delta, shake) in CASES {
            let moved = shake_offset(kind, updates, delta);
            assert!(
                (moved - shake).abs() < 1e-3,
                "{kind:?} {updates} shake {moved}"
            );
        }
    }

    #[test]
    fn fade_runs_in_for_a_new_toast_and_out_for_a_leaving_one() {
        const CASES: &[(Phase, f32, f32)] = &[
            (Phase::Shown, 0.0, 0.0),
            (Phase::Shown, 1.0, 1.0),
            (Phase::Leaving, 0.0, 1.0),
            (Phase::Leaving, 1.0, 0.0),
        ];
        for &(phase, delta, opacity) in CASES {
            assert!(
                (fade(phase, delta) - opacity).abs() < 1e-6,
                "{phase:?} {delta}"
            );
        }
    }
}
