pub(crate) fn open_envelope(text: &str) -> Option<(&str, u64, &str)> {
    let (address, frame) = text.split_once(':')?;
    let (token, generation) = address.split_once('.')?;
    Some((token, generation.parse().ok()?, frame))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn splits_the_token_and_the_generation_from_the_frame() {
        assert_eq!(
            open_envelope(r#"ab12.7:{"a":1}"#),
            Some(("ab12", 7, r#"{"a":1}"#)),
            "wrapped frame"
        );
    }

    #[test]
    fn anything_else_is_not_an_envelope() {
        const CASES: &[(&str, &str)] = &[
            ("no address", "{}"),
            ("no token", "7:{}"),
            ("a page without a generation", "ab12.null:{}"),
        ];
        for (name, text) in CASES {
            assert_eq!(open_envelope(text), None, "{name}");
        }
    }
}
