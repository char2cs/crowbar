use gpui::{App, PlatformInput, TouchEvent, TouchId, TouchPhase, Window};

pub fn let_go(
    finger: u64,
    window: &mut Window,
    cx: &mut App,
) {
    let gone = TouchEvent {
        id: TouchId(finger),
        phase: TouchPhase::Cancelled,
        ..TouchEvent::default()
    };
    window.dispatch_event(PlatformInput::Touch(gone), cx);
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    type Case = (&'static str, &'static [(TouchPhase, f32)]);

    const LOST: u64 = 7;
    const ROW: &str = "row inv demo";
    const CASES: [Case; 2] = [
        ("at rest", &[(TouchPhase::Started, 0.0)]),
        (
            "moving",
            &[(TouchPhase::Started, 0.0), (TouchPhase::Moved, 90.0)],
        ),
    ];

    fn lose_a_finger(
        opened: &mut Opened,
        phases: &[(TouchPhase, f32)],
    ) {
        let at = opened.part(ROW).center();
        for (phase, along) in phases {
            opened.touch((LOST, *phase), at + point(px(0.0), px(*along)));
        }
    }

    #[gpui::test]
    fn a_tap_counts_after_a_finger_whose_end_never_came(cx: &mut TestAppContext) {
        for (name, phases) in CASES {
            let mut opened = open(cx, (Route::default(), px(402.0)));
            lose_a_finger(&mut opened, phases);
            opened.tap(ROW);
            assert_eq!(opened.standing().1, 0, "{name}: GPUI waits for the finger");
            opened.window.update(|window, cx| let_go(LOST, window, cx));
            opened.tap(ROW);
            assert_eq!(opened.standing().1, 1, "{name}");
        }
    }
}
