use serde::Deserialize;

#[derive(Clone, Copy, Debug, Deserialize, Eq, PartialEq)]
#[serde(rename_all = "lowercase")]
pub enum Visibility {
    Always,
    Owned,
    Stated,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_always_owned_and_stated_are_read() {
        let cases = [
            ("\"always\"", Some(Visibility::Always)),
            ("\"owned\"", Some(Visibility::Owned)),
            ("\"stated\"", Some(Visibility::Stated)),
            ("\"sometimes\"", None),
        ];
        for (json, expected) in cases {
            assert_eq!(
                serde_json::from_str::<Visibility>(json).ok(),
                expected,
                "{json}"
            );
        }
    }
}
