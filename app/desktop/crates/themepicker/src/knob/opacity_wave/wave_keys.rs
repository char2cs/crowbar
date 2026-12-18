use gpui::{Context, Keystroke};
use gradient::Backing;

use crate::knob::knob_button::unchorded;
use crate::knob::opacity_wave::{STEP, nudged};
use crate::theme_picker::ThemePicker;

const UP: f64 = 1.0;
const DOWN: f64 = -1.0;
const PAGES: f64 = 10.0;

impl ThemePicker {
    pub(super) fn key_slider(
        &mut self,
        stroke: &Keystroke,
        cx: &mut Context<'_, Self>,
    ) {
        let keyed =
            unchorded(stroke).and_then(|key| keyed_value(key, self.strength(), self.backing));
        let Some(value) = keyed else {
            return;
        };
        cx.stop_propagation();
        self.slide(value, cx);
    }
}

fn keyed_value(
    key: &str,
    value: f64,
    backing: Backing,
) -> Option<f64> {
    let (floor, ceiling) = (backing.opacity_floor(), backing.opacity_ceiling());
    let page = ((ceiling - floor) / PAGES / STEP).round().max(1.0);
    let steps = match key {
        "right" | "up" => UP,
        "left" | "down" => DOWN,
        "pageup" => page,
        "pagedown" => -page,
        "home" => return Some(floor),
        "end" => return Some(ceiling),
        _ => return None,
    };
    Some(nudged(value, steps, backing))
}

#[cfg(test)]
mod tests {
    use gpui::{MouseButton, TestAppContext};

    use crate::test_support::{Opened, dots, open};

    type Case = (&'static str, f64);

    fn focused(cx: &mut TestAppContext) -> Opened<'_> {
        let mut editor = open(cx, dots(1));
        let thumb = editor.center("theme-thumb");
        editor.press(thumb, MouseButton::Left);
        editor.release(thumb, MouseButton::Left);
        editor
    }

    #[gpui::test]
    fn a_pressed_slider_takes_the_keys_of_a_range_input(cx: &mut TestAppContext) {
        const CASES: &[Case] = &[
            ("right", 0.501),
            ("up", 0.502),
            ("left", 0.501),
            ("down", 0.5),
            ("down down", 0.498),
            ("pageup", 0.553),
            ("pagedown pagedown", 0.443),
            ("home", 0.25),
            ("pagedown", 0.25),
            ("end", 0.8),
            ("pageup", 0.8),
        ];
        let editor = focused(cx);
        for &(keys, value) in CASES {
            editor.window.simulate_keystrokes(keys);
            let found = editor.theme().opacity();
            assert!((found - value).abs() < 1e-9, "{keys}: {found}");
        }
    }

    #[gpui::test]
    fn the_arrow_keys_tick_and_stop_at_the_ends(cx: &mut TestAppContext) {
        let editor = focused(cx);
        editor.window.simulate_keystrokes("right right");
        assert_eq!(editor.ticks(), 1, "one new tenth");
        editor
            .picker
            .update(editor.window, |picker, cx| picker.slide(0.8, cx));
        editor.events();
        editor.window.simulate_keystrokes("right up");
        assert_eq!(editor.events(), [], "at the ceiling");
    }

    #[gpui::test]
    fn a_chord_or_an_unfocused_slider_moves_nothing(cx: &mut TestAppContext) {
        let mut editor = focused(cx);
        editor
            .window
            .simulate_keystrokes("cmd-right ctrl-left alt-up x");
        assert_eq!(editor.events(), [], "chords are not arrows");
        editor.click("theme-page-right");
        editor.click("theme-swatch-1-0");
        editor.events();
        editor.window.simulate_keystrokes("right");
        assert_eq!(editor.events(), [], "the keyboard left the slider");
    }
}
