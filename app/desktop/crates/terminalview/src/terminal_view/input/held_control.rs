use gpui::Context;
use terminal::{KeyInput, Modifiers};

use crate::terminal_view::TerminalView;
use crate::terminal_view::input::key_conversion::meta_text;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub enum HeldControl {
    #[default]
    Up,
    ForOneKey,
    Locked,
}

impl HeldControl {
    const fn tapped(self) -> Self {
        match self {
            Self::Up => Self::ForOneKey,
            Self::ForOneKey => Self::Locked,
            Self::Locked => Self::Up,
        }
    }

    const fn after_a_key(self) -> Self {
        match self {
            Self::Locked => Self::Locked,
            Self::Up | Self::ForOneKey => Self::Up,
        }
    }
}

impl TerminalView {
    #[must_use]
    pub const fn held_control(&self) -> HeldControl {
        self.control
    }

    pub fn tap_control(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.control = self.control.tapped();
        cx.notify();
    }

    pub fn press_key(
        &mut self,
        key: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(bytes) = self.encode_held(&bare(key)) {
            self.send_bytes(&bytes, cx);
        }
    }

    #[must_use]
    pub const fn is_composing(&self) -> bool {
        self.preedit.is_some()
    }

    pub fn press_chord(
        &mut self,
        (modifiers, key): (Modifiers, &str),
        cx: &mut Context<'_, Self>,
    ) {
        let input = KeyInput {
            key: key.to_owned(),
            text: meta_text(key, modifiers),
            modifiers,
        };
        if let Some(bytes) = self.encode_held(&input) {
            self.send_bytes(&bytes, cx);
        }
    }

    pub fn type_text(
        &mut self,
        text: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if self.control == HeldControl::Up {
            return self.send_text(text, cx);
        }
        let key = bare(&text.to_lowercase());
        match self.encode_held(&key) {
            Some(bytes) => self.send_bytes(&bytes, cx),
            None => self.send_text(text, cx),
        }
    }

    pub(super) fn encode_held(
        &mut self,
        input: &KeyInput,
    ) -> Option<Vec<u8>> {
        if self.control == HeldControl::Up {
            return self.terminal.encode_key(input);
        }
        let held = KeyInput {
            modifiers: input.modifiers.with(Modifiers::CONTROL),
            ..input.clone()
        };
        let bytes = self.terminal.encode_key(&held)?;
        self.control = self.control.after_a_key();
        Some(bytes)
    }
}

fn bare(key: &str) -> KeyInput {
    KeyInput {
        key: key.to_owned(),
        text: None,
        modifiers: Modifiers::NONE,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::{focus, open, typed};

    #[gpui::test]
    fn a_pressed_key_sends_what_a_shell_expects(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        let cases = [
            ("escape", "\x1b"),
            ("tab", "\t"),
            ("up", "\x1b[A"),
            ("down", "\x1b[B"),
            ("right", "\x1b[C"),
            ("left", "\x1b[D"),
        ];
        for (key, expected) in cases {
            harness.view.update(cx, |view, cx| view.press_key(key, cx));
            assert_eq!(typed(&harness), expected, "{key}");
        }
    }

    #[gpui::test]
    fn a_chord_is_what_the_same_keys_send_on_the_desktop(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        let (control, option) = (Modifiers::CONTROL, Modifiers::ALT);
        let shifted = option.with(Modifiers::SHIFT);
        let cases = [
            (control, "c", "\x03"),
            (control, "z", "\x1a"),
            (option, "b", "\x1bb"),
            (shifted, "b", "\x1bB"),
            (option.with(control), "d", "\x1b\x04"),
        ];
        for (modifiers, key, expected) in cases {
            harness
                .view
                .update(cx, |view, cx| view.press_chord((modifiers, key), cx));
            assert_eq!(typed(&harness), expected, "{key}");
        }
    }

    fn typed_after(
        taps: usize,
        cx: &mut TestAppContext,
    ) -> (String, HeldControl) {
        let (harness, cx) = open(cx);
        for _ in 0..taps {
            harness.view.update(cx, TerminalView::tap_control);
        }
        harness.view.update(cx, |view, cx| view.type_text("c", cx));
        harness.view.update(cx, |view, cx| view.type_text("c", cx));
        let held = harness.view.read_with(cx, |view, _| view.held_control());
        (typed(&harness), held)
    }

    #[gpui::test]
    fn control_is_held_for_one_key_or_until_it_is_let_go(cx: &mut TestAppContext) {
        let cases = [
            (0, "cc", HeldControl::Up),
            (1, "\x03c", HeldControl::Up),
            (2, "\x03\x03", HeldControl::Locked),
            (3, "cc", HeldControl::Up),
        ];
        for (taps, expected, left) in cases {
            let (sent, held) = typed_after(taps, cx);
            assert_eq!((sent.as_str(), held), (expected, left), "{taps} taps");
        }
    }

    #[gpui::test]
    fn a_key_of_a_real_keyboard_is_held_too(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        focus(&harness, cx);
        harness.view.update(cx, TerminalView::tap_control);
        cx.simulate_keystrokes("c");
        assert_eq!(typed(&harness), "\x03");
    }
}
