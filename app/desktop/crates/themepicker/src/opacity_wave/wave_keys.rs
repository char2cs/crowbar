use gpui::{Context, Keystroke};

use crate::controls::unchorded;
use crate::opacity_wave::nudged;
use crate::theme_picker::ThemePicker;

const UP: f64 = 1.0;
const DOWN: f64 = -1.0;

impl ThemePicker {
    pub(super) fn key_slider(
        &mut self,
        stroke: &Keystroke,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(steps) = unchorded(stroke).and_then(steps_of) else {
            return;
        };
        cx.stop_propagation();
        let value = nudged(self.strength(), steps, self.setup.backing);
        self.slide(value, cx);
    }
}

fn steps_of(key: &str) -> Option<f64> {
    match key {
        "right" | "up" => Some(UP),
        "left" | "down" => Some(DOWN),
        _ => None,
    }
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
    fn the_arrow_keys_move_a_pressed_slider_by_one_step(cx: &mut TestAppContext) {
        const CASES: &[Case] = &[
            ("right", 0.501),
            ("up", 0.502),
            ("left", 0.501),
            ("down", 0.5),
            ("down down", 0.498),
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
