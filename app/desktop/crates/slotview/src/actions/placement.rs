use serde::Deserialize;

#[derive(Clone, Copy, Debug, Deserialize, Eq, PartialEq)]
#[serde(rename_all = "lowercase")]
pub enum Placement {
    Hover,
    Menu,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_hover_and_menu_are_read() {
        let cases = [
            ("\"hover\"", Some(Placement::Hover)),
            ("\"menu\"", Some(Placement::Menu)),
            ("\"toolbar\"", None),
            ("\"\"", None),
        ];
        for (json, expected) in cases {
            assert_eq!(
                serde_json::from_str::<Placement>(json).ok(),
                expected,
                "{json}"
            );
        }
    }
}
