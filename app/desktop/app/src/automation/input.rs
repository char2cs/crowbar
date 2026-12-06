use chord::Chord;
use gpui::{Keystroke, Modifiers};

const PRIMARY_IS_COMMAND: bool = cfg!(target_os = "macos");
const MODIFIER_WORDS: [&str; 3] = ["mod", "shift", "alt"];
const KEY_NAMES: [(&str, &str); 5] = [
    ("arrowleft", "left"),
    ("arrowright", "right"),
    ("arrowup", "up"),
    ("arrowdown", "down"),
    (" ", "space"),
];

pub(crate) fn keystroke(text: &str) -> Option<Keystroke> {
    let chord = Chord::parse(text)?;
    let mut modifiers = Modifiers::default();
    let mut rest = chord.as_str();
    while let Some((word, tail)) = split_modifier(rest) {
        hold(&mut modifiers, word);
        rest = tail;
    }
    Some(Keystroke {
        modifiers,
        key: key_name(rest),
        key_char: None,
    })
}

pub(crate) fn typed(text: &str) -> Vec<Keystroke> {
    text.chars().map(character).collect()
}

fn character(typed: char) -> Keystroke {
    let key = match typed {
        '\n' => "enter".to_owned(),
        '\t' => "tab".to_owned(),
        other => key_name(&other.to_string()),
    };
    Keystroke {
        modifiers: Modifiers::default(),
        key,
        key_char: Some(typed.to_string()),
    }
}

fn split_modifier(text: &str) -> Option<(&'static str, &str)> {
    MODIFIER_WORDS.iter().find_map(|word| {
        let tail = text.strip_prefix(word)?.strip_prefix('+')?;
        (!tail.is_empty()).then_some((*word, tail))
    })
}

fn hold(
    modifiers: &mut Modifiers,
    word: &str,
) {
    match word {
        "mod" if PRIMARY_IS_COMMAND => modifiers.platform = true,
        "mod" => modifiers.control = true,
        "shift" => modifiers.shift = true,
        _ => modifiers.alt = true,
    }
}

fn key_name(key: &str) -> String {
    KEY_NAMES
        .iter()
        .find(|(from, _)| *from == key)
        .map_or(key, |(_, to)| *to)
        .to_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_chord_becomes_the_keystroke_a_window_reports() {
        let primary = Modifiers {
            control: !PRIMARY_IS_COMMAND,
            platform: PRIMARY_IS_COMMAND,
            ..Modifiers::default()
        };
        let cases = [
            ("mod+n", primary, "n"),
            (
                "mod+shift+alt+arrowleft",
                Modifiers {
                    shift: true,
                    alt: true,
                    ..primary
                },
                "left",
            ),
            ("enter", Modifiers::default(), "enter"),
            ("mod++", primary, "+"),
            (
                "alt+mod+`",
                Modifiers {
                    alt: true,
                    ..primary
                },
                "`",
            ),
        ];
        for (text, modifiers, key) in cases {
            let stroke = keystroke(text).unwrap();
            assert_eq!(
                (stroke.modifiers, stroke.key.as_str(), stroke.key_char),
                (modifiers, key, None),
                "{text}"
            );
        }
    }

    #[test]
    fn text_that_is_not_a_chord_is_refused() {
        for text in ["", "mod+", "shift", "mod+mod+t"] {
            assert_eq!(keystroke(text), None, "{text:?}");
        }
    }

    #[test]
    fn typing_sends_one_character_stroke_per_character() {
        let strokes = typed("a B\n");
        let seen: Vec<(&str, Option<&str>)> = strokes
            .iter()
            .map(|stroke| (stroke.key.as_str(), stroke.key_char.as_deref()))
            .collect();
        assert_eq!(
            seen,
            [
                ("a", Some("a")),
                ("space", Some(" ")),
                ("B", Some("B")),
                ("enter", Some("\n")),
            ]
        );
        assert!(typed("").is_empty(), "empty text");
    }
}
