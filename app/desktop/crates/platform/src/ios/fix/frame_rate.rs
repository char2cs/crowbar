use objc2::runtime::{AnyClass, AnyObject, Sel};
use objc2::{MainThreadMarker, msg_send, sel};
use objc2_quartz_core::{CADisplayLink, CAFrameRateRange};

use crate::ios::page::uikit_parent::frames_a_second;
use crate::macos::runtime::{replace, untyped};

const STEADY: f32 = 80.0;

pub fn draw_at_full_rate() {
    let Some(timer) = timer() else {
        return;
    };
    let names = (sel!(renderFrame:), sel!(crowbarRenderFrame:));
    let with: extern "C-unwind" fn(_, _, _) = render;
    replace(timer, names, untyped(with as *const ()));
}

#[must_use]
pub fn finds_frame_timer() -> bool {
    timer().is_some()
}

fn timer() -> Option<&'static AnyClass> {
    AnyClass::get(c"GPUIIosSceneDelegate")
        .filter(|class| class.instance_method(sel!(renderFrame:)).is_some())
}

#[expect(unsafe_code, reason = "calls the method this one replaced")]
extern "C-unwind" fn render(
    delegate: &AnyObject,
    _: Sel,
    link: &CADisplayLink,
) {
    let most = MainThreadMarker::new().and_then(frames_a_second);
    if let Some(most) = most.filter(|most| link.preferredFrameRateRange().maximum < *most) {
        link.setPreferredFrameRateRange(range(most));
    }
    // SAFETY: the kept method is the original, with the same signature.
    unsafe { msg_send![delegate, crowbarRenderFrame: link] }
}

fn range(most: f32) -> CAFrameRateRange {
    CAFrameRateRange {
        minimum: most.min(STEADY),
        maximum: most,
        preferred: most,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_timer_asks_for_all_the_screen_can_show() {
        for (most, minimum) in [(120.0, 80.0), (60.0, 60.0)] {
            let asked = range(most);
            assert_eq!(
                [asked.minimum, asked.maximum, asked.preferred],
                [minimum, most, most]
            );
        }
    }
}
