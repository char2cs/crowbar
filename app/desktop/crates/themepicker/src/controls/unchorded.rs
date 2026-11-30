use gpui::Keystroke;

pub(crate) fn unchorded(stroke: &Keystroke) -> Option<&str> {
    let held = stroke.modifiers;
    let chorded = held.control || held.alt || held.platform;
    (!chorded).then_some(stroke.key.as_str())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_key_without_a_command_modifier_is_read() {
        const CASES: &[(&str, Option<&str>)] = &[
            ("up", Some("up")),
            ("shift-up", Some("up")),
            ("cmd-up", None),
            ("ctrl-up", None),
            ("alt-up", None),
        ];
        for &(typed, key) in CASES {
            let stroke = Keystroke::parse(typed).expect("a keystroke");
            assert_eq!(unchorded(&stroke), key, "{typed}");
        }
    }
}
