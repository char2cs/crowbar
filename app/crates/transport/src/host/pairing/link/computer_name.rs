pub(crate) const MAX_NAME_CHARS: usize = 64;

pub(crate) fn computer_name(text: &str) -> Option<String> {
    let printable: String = text.chars().filter(|c| !c.is_control()).collect();
    let short: String = printable.trim().chars().take(MAX_NAME_CHARS).collect();
    Some(short.trim_end().to_owned()).filter(|name| !name.is_empty())
}

#[cfg(test)]
mod tests {
    use super::*;

    const CASES: [(&str, Option<&str>); 4] = [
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
