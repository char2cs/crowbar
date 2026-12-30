use objc2_ui_kit::UIViewAnimationOptions;

use crate::intent::keyboard_motion::KeyboardMotion;

const CURVE_SHIFT: usize = 16;

pub(super) fn options(motion: KeyboardMotion) -> UIViewAnimationOptions {
    UIViewAnimationOptions(motion.curve << CURVE_SHIFT)
        | UIViewAnimationOptions::BeginFromCurrentState
        | UIViewAnimationOptions::AllowUserInteraction
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_keyboard_s_curve_is_asked_of_uikit_where_it_reads_curves() {
        let motion = |curve| KeyboardMotion {
            height: 336.0,
            seconds: 0.25,
            curve,
        };
        for (curve, bits) in [(0, 0), (3, 0x3_0000), (7, 0x7_0000)] {
            let options = options(motion(curve));
            assert!(options.contains(UIViewAnimationOptions(bits)), "{curve}");
        }
    }
}
