use gpui::Context;
use sheet::{Button, Role};
use terminalview::{HeldControl, TerminalView};

use crate::terminal_page::TerminalPage;
use crate::terminal_page::chords::{chord_of, held};
use crate::terminal_page::said::Said;

const CONTROL: &str = "control";
const KEYS: [(&str, &str); 7] = [
    ("escape", "esc"),
    ("tab", "tab"),
    (CONTROL, "ctrl"),
    ("up", "↑"),
    ("down", "↓"),
    ("left", "←"),
    ("right", "→"),
];
const SIGNS: [&str; 5] = ["/", "-", "|", "~", "."];

impl TerminalPage {
    pub(super) fn offer_keys(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        cx.emit(Said::Keys(key_row(self.control)));
    }

    pub(super) fn follow_control(
        &mut self,
        control: HeldControl,
        cx: &mut Context<'_, Self>,
    ) {
        if self.control != control {
            self.control = control;
            self.offer_keys(cx);
        }
    }

    pub(crate) fn press(
        &self,
        key: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.view.update(cx, |view, cx| pressed(view, key, cx));
    }
}

fn pressed(
    view: &mut TerminalView,
    key: &str,
    cx: &mut Context<'_, TerminalView>,
) {
    if key == CONTROL {
        return view.tap_control(cx);
    }
    if SIGNS.contains(&key) {
        return view.type_text(key, cx);
    }
    if let Some(chord) = chord_of(key) {
        view.press_chord((held(&chord.modifiers), &chord.key), cx);
    }
}

fn key_row(control: HeldControl) -> Vec<Button> {
    let keys = KEYS.into_iter();
    let signs = SIGNS.into_iter().map(|sign| (sign, sign));
    let row = keys.chain(signs);
    row.map(|named| button(named, control)).collect()
}

fn button(
    (id, title): (&str, &str),
    control: HeldControl,
) -> Button {
    Button {
        id: id.to_owned(),
        title: title.to_owned(),
        role: role_of(id, control),
        enabled: true,
    }
}

fn role_of(
    id: &str,
    control: HeldControl,
) -> Role {
    if id == CONTROL && control != HeldControl::Up {
        return Role::Main;
    }
    Role::Plain
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn each_key_sends_what_a_shell_expects(cx: &mut TestAppContext) {
        let cases = [
            (vec!["escape"], "\u{1b}"),
            (vec!["tab"], "\t"),
            (vec!["up"], "\u{1b}[A"),
            (vec!["down"], "\u{1b}[B"),
            (vec!["right"], "\u{1b}[C"),
            (vec!["left"], "\u{1b}[D"),
            (vec!["|", "/"], "|/"),
            (vec!["control", "right"], "\u{1b}[1;5C"),
            (vec!["elsewhere"], ""),
        ];
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        let daemon = screen.connect_terminal();
        screen.press("terminal");
        for (keys, sent) in cases {
            screen.press_keys(&keys);
            assert_eq!(daemon.typed(), sent, "{keys:?}");
        }
    }

    #[gpui::test]
    fn ctrl_holds_for_one_key_and_locks_with_two_taps(cx: &mut TestAppContext) {
        let cases = [
            (1, "\u{3}c", false),
            (2, "\u{3}\u{3}", true),
            (3, "cc", false),
        ];
        for (taps, sent, stays) in cases {
            let mut screen = Screen::open(cx);
            screen.press("open terminal");
            let daemon = screen.connect_terminal();
            screen.press("terminal");
            screen.press_keys(&["control"].repeat(taps));
            screen.type_text("cc");
            assert_eq!(daemon.typed(), sent, "{taps} taps");
            assert_eq!(screen.is_control_held(), stays, "{taps} taps");
        }
    }

    #[gpui::test]
    fn the_keys_go_with_a_terminal_that_ends(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        screen.connect_terminal();
        screen.press("terminal");
        assert_ne!(screen.offered_keys(), [] as [String; 0]);
        screen.session_told(ptysession::Report::Gone);
        assert_eq!(screen.offered_keys(), [] as [String; 0]);
        assert_eq!(screen.shortcuts(), []);
    }

    #[gpui::test]
    fn the_keys_go_with_the_keyboard(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        screen.connect_terminal();
        screen.press("terminal");
        assert_eq!(
            screen.offered_keys().first().map(String::as_str),
            Some("escape")
        );
        screen.open_file("a.rs");
        screen.cx.update(gpui::Window::blur);
        screen.settle();
        assert_eq!(screen.offered_keys(), [] as [String; 0]);
    }

    #[gpui::test]
    fn the_arrows_stand_as_in_the_thread_s_terminal(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        screen.connect_terminal();
        screen.press("terminal");
        let keys = screen.offered_keys();
        assert_eq!(keys[3..7], ["up", "down", "left", "right"]);
    }
}
