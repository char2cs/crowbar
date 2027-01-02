use std::ops::RangeInclusive;

use sheet::{Modifier, Shortcut};
use terminal::Modifiers;

const LETTERS: RangeInclusive<char> = 'a'..='z';
const DIGITS: RangeInclusive<char> = '0'..='9';
const MARKS: [char; 11] = ['.', ',', '/', '-', '=', '[', ']', '\\', ';', '\'', '`'];
const NAMED: [&str; 8] = [
    "escape",
    "tab",
    "enter",
    "backspace",
    "up",
    "down",
    "left",
    "right",
];
const WITH_CONTROL: [&str; 5] = ["space", "[", "]", "\\", "/"];
const WITH_NAMED: [&[Modifier]; 5] = [
    &[],
    &[Modifier::Shift],
    &[Modifier::Control],
    &[Modifier::Option],
    &[Modifier::Option, Modifier::Shift],
];
const WITH_LETTERS: [&[Modifier]; 4] = [
    &[Modifier::Control],
    &[Modifier::Option],
    &[Modifier::Option, Modifier::Shift],
    &[Modifier::Control, Modifier::Option],
];

pub(crate) fn chords() -> Vec<Shortcut> {
    let named = WITH_NAMED
        .into_iter()
        .flat_map(|held| NAMED.map(|key| chord(held, key)));
    let letters = WITH_LETTERS
        .into_iter()
        .flat_map(|held| LETTERS.map(|key| chord(held, &key.to_string())));
    let signs = DIGITS.chain(MARKS);
    let signs = signs.map(|key| chord(&[Modifier::Option], &key.to_string()));
    let controls = WITH_CONTROL.map(|key| chord(&[Modifier::Control], key));
    named.chain(letters).chain(signs).chain(controls).collect()
}

pub(super) fn chord_of(id: &str) -> Option<Shortcut> {
    chords().into_iter().find(|chord| chord.id == id)
}

pub(super) fn held(modifiers: &[Modifier]) -> Modifiers {
    let flags = modifiers.iter().map(|modifier| match modifier {
        Modifier::Command => Modifiers::PLATFORM,
        Modifier::Shift => Modifiers::SHIFT,
        Modifier::Option => Modifiers::ALT,
        Modifier::Control => Modifiers::CONTROL,
    });
    flags.fold(Modifiers::NONE, Modifiers::with)
}

fn chord(
    held: &[Modifier],
    key: &str,
) -> Shortcut {
    let names = held.iter().map(|modifier| match modifier {
        Modifier::Command => "command",
        Modifier::Shift => "shift",
        Modifier::Option => "option",
        Modifier::Control => "control",
    });
    let words: Vec<_> = names.chain([key]).collect();
    Shortcut {
        id: words.join("-"),
        key: key.to_owned(),
        modifiers: held.to_vec(),
        title: String::new(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Modifier;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_real_keyboard_s_keys_reach_the_shell_as_on_the_desktop(cx: &mut TestAppContext) {
        type Case = (&'static [Modifier], &'static str, &'static str);
        const CASES: [Case; 14] = [
            (&[], "escape", "\u{1b}"),
            (&[], "up", "\u{1b}[A"),
            (&[], "enter", "\r"),
            (&[], "backspace", "\u{7f}"),
            (&[Modifier::Shift], "tab", "\u{1b}[Z"),
            (&[Modifier::Shift], "enter", "\u{1b}[13;2u"),
            (&[Modifier::Control], "right", "\u{1b}[1;5C"),
            (&[Modifier::Option], "left", "\u{1b}[1;3D"),
            (&[Modifier::Option], "backspace", "\u{1b}\u{7f}"),
            (&[Modifier::Control], "c", "\u{3}"),
            (&[Modifier::Control], "space", "\0"),
            (&[Modifier::Option], "b", "\u{1b}b"),
            (&[Modifier::Option], "-", "\u{1b}-"),
            (&[Modifier::Control, Modifier::Option], "d", "\u{1b}\u{4}"),
        ];
        let mut screen = Screen::open(cx);
        assert_eq!(screen.shortcuts(), []);
        screen.press("open terminal");
        let daemon = screen.connect_terminal();
        screen.press("terminal");
        for (held, key, sent) in CASES {
            let mut offered = screen.shortcuts().into_iter();
            let chord = offered.find(|one| one.key == key && one.modifiers == held);
            screen.press_shortcut(&chord.expect(key).id);
            assert_eq!(daemon.typed(), sent, "{held:?} {key}");
        }
        screen.press_shortcut("control-elsewhere");
        assert_eq!(daemon.typed(), "");
        screen.open_file("a.rs");
        screen.cx.update(gpui::Window::blur);
        screen.settle();
        let left: Vec<_> = screen.shortcuts().into_iter().map(|it| it.id).collect();
        assert_eq!(left, ["find-in-file"], "only the file's own");
    }

    #[gpui::test]
    fn an_input_method_keeps_its_keys_while_it_composes(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        screen.press("terminal");
        screen.compose_in_the_terminal("か");
        assert_eq!(screen.shortcuts(), []);
        screen.compose_in_the_terminal("");
        assert_ne!(screen.shortcuts(), []);
    }
}
