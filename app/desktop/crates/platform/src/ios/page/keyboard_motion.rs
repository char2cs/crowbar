use objc2_ui_kit::UIViewAnimationOptions;

const CURVE_SHIFT: usize = 16;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct KeyboardMotion {
    pub height: f64,
    pub seconds: f64,
    pub curve: usize,
}

impl KeyboardMotion {
    pub(super) fn options(self) -> UIViewAnimationOptions {
        UIViewAnimationOptions(self.curve << CURVE_SHIFT)
            | UIViewAnimationOptions::BeginFromCurrentState
            | UIViewAnimationOptions::AllowUserInteraction
    }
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
            let options = motion(curve).options();
            assert!(options.contains(UIViewAnimationOptions(bits)), "{curve}");
        }
    }
}
