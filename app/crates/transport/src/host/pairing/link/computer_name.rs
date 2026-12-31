pub(crate) const MAX_NAME_CHARS: usize = 64;

const TEXT_TURNERS: [char; 12] = [
    '\u{61c}', '\u{200e}', '\u{200f}', '\u{202a}', '\u{202b}', '\u{202c}', '\u{202d}', '\u{202e}',
    '\u{2066}', '\u{2067}', '\u{2068}', '\u{2069}',
];

pub(crate) fn computer_name(text: &str) -> Option<String> {
    let printable: String = text.chars().filter(|c| is_shown(*c)).collect();
    let short: String = printable.trim().chars().take(MAX_NAME_CHARS).collect();
    Some(short.trim_end().to_owned()).filter(|name| !name.is_empty())
}

fn is_shown(c: char) -> bool {
    !c.is_control() && !TEXT_TURNERS.contains(&c)
}

#[cfg(test)]
mod tests {
    use super::*;

    const CASES: [(&str, Option<&str>); 6] = [
        (
            "\u{202e}caM\u{2066} oidutS\u{200f}\u{61c}",
            Some("caM oidutS"),
        ),
        ("\u{202a}\u{2069}", None),
        ("Studio Mac", Some("Studio Mac")),
        ("\n Stu\u{0}dio \t", Some("Studio")),
        (" \r\n ", None),
        ("", None),
    ];

    #[test]
    fn a_name_is_what_can_be_shown_of_it() {
        for (text, wanted) in CASES {
            assert_eq!(computer_name(text).as_deref(), wanted, "{text:?}");
        }
    }
}
