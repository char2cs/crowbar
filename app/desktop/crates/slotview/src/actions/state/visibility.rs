use serde::Deserialize;

#[derive(Clone, Copy, Debug, Deserialize, Eq, PartialEq)]
#[serde(rename_all = "lowercase")]
pub enum Visibility {
    Always,
    Owned,
    Stated,
    Thread,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_declared_rules_are_read() {
        let cases = [
            ("\"always\"", Some(Visibility::Always)),
            ("\"owned\"", Some(Visibility::Owned)),
            ("\"stated\"", Some(Visibility::Stated)),
            ("\"thread\"", Some(Visibility::Thread)),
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
