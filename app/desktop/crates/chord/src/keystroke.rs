mod modifier;
mod modifiers;
mod physical_key;

pub use modifier::Modifier;
pub use modifiers::Modifiers;
pub use physical_key::PhysicalKey;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Keystroke {
    pub modifiers: Modifiers,
    pub key: String,
    pub physical: Option<PhysicalKey>,
}

const CHORD_NAMES: [(Modifier, &str); 3] = [
    (Modifier::Primary, "mod"),
    (Modifier::Shift, "shift"),
    (Modifier::Alt, "alt"),
];

impl Keystroke {
    #[must_use]
    pub fn chord(&self) -> Option<String> {
        let (modifiers, typed) = self.spelled();
        let key = dom_key(typed)?;
        let held = CHORD_NAMES
            .iter()
            .filter(|(modifier, _)| modifiers.contains(*modifier))
            .map(|&(_, name)| name);
        let parts: Vec<&str> = held.chain(std::iter::once(key.as_str())).collect();
        Some(parts.join("+"))
    }

    fn spelled(&self) -> (Modifiers, &str) {
        let shifted = self.physical.as_ref().filter(|at| {
            let primary = self.modifiers.contains(Modifier::Primary);
            primary && at.modifiers.contains(Modifier::Shift)
        });
        let Some(at) = shifted else {
            return (self.modifiers, &self.key);
        };
        let digit = at.code.bytes().all(|byte| byte.is_ascii_digit());
        if !digit {
            return (at.modifiers, &self.key);
        }
        (at.modifiers, &at.code)
    }
}

const MODIFIER_KEYS: &[&str] = &[
    "shift", "control", "ctrl", "alt", "option", "meta", "command", "cmd", "platform", "function",
    "fn", "super",
];

const RENAMED: &[(&str, &str)] = &[
    ("left", "arrowleft"),
    ("right", "arrowright"),
    ("up", "arrowup"),
    ("down", "arrowdown"),
    ("space", " "),
];

fn dom_key(key: &str) -> Option<String> {
    let lowered = key.to_lowercase();
    if lowered.is_empty() || MODIFIER_KEYS.contains(&lowered.as_str()) {
        return None;
    }
    let renamed = RENAMED
        .iter()
        .find(|(from, _)| *from == lowered)
        .map_or(lowered.as_str(), |(_, to)| *to);
    Some(renamed.to_owned())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn stroke(
        modifiers: &str,
        key: &str,
    ) -> Keystroke {
        let held = [
            ("mod", Modifier::Primary),
            ("shift", Modifier::Shift),
            ("alt", Modifier::Alt),
        ];
        Keystroke {
            modifiers: held
                .into_iter()
                .filter(|(name, _)| modifiers.contains(name))
                .map(|(_, modifier)| modifier)
                .collect(),
            key: key.to_owned(),
            physical: None,
        }
    }

    fn on_key(
        typed: (&str, &str),
        place: (&str, &str),
    ) -> Keystroke {
        let at = stroke(place.0, place.1);
        let physical = PhysicalKey {
            code: at.key,
            modifiers: at.modifiers,
        };
        Keystroke {
            physical: Some(physical),
            ..stroke(typed.0, typed.1)
        }
    }

    #[test]
    fn a_shifted_key_is_spelled_as_a_web_page_spells_it() {
        let cases = [
            (on_key(("mod", "!"), ("mod shift", "1")), "mod+shift+1"),
            (on_key(("mod", "}"), ("mod shift", "]")), "mod+shift+}"),
            (
                on_key(("mod shift", "t"), ("mod shift", "t")),
                "mod+shift+t",
            ),
            (on_key(("mod", "]"), ("mod", "]")), "mod+]"),
            (on_key(("", "?"), ("shift", "/")), "?"),
        ];
        for (input, expected) in cases {
            assert_eq!(input.chord().as_deref(), Some(expected), "{input:?}");
        }
    }

    #[test]
    fn modifiers_come_in_the_canonical_order() {
        let cases = [
            (stroke("mod", "t"), Some("mod+t")),
            (stroke("mod shift", "T"), Some("mod+shift+t")),
            (
                stroke("mod shift alt", "left"),
                Some("mod+shift+alt+arrowleft"),
            ),
            (stroke("alt", "n"), Some("alt+n")),
            (stroke("", "escape"), Some("escape")),
            (stroke("", "space"), Some(" ")),
            (stroke("", "`"), Some("`")),
            (stroke("mod", "shift"), None),
            (stroke("", "control"), None),
            (stroke("", ""), None),
        ];
        for (input, expected) in cases {
            assert_eq!(input.chord().as_deref(), expected, "{input:?}");
        }
    }
}
