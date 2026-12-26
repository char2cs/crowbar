use serde::Serialize;

use crate::system::automation::report::snapshot::overlay::field::Field;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct Modal {
    name: &'static str,
    fields: Vec<Field>,
}

impl Modal {
    pub(crate) fn named(
        name: &'static str,
        fields: Vec<(&'static str, String)>,
    ) -> Self {
        Self {
            name,
            fields: Field::listed(fields),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_modal_serialises_under_its_name_with_its_fields() {
        let cases = [
            (
                Modal::named("file-prompt", vec![]),
                r#"{"name":"file-prompt","fields":[]}"#,
            ),
            (
                Modal::named("name-prompt", vec![("name", "x".to_owned())]),
                r#"{"name":"name-prompt","fields":[{"name":"name","value":"x"}]}"#,
            ),
        ];
        for (modal, expected) in cases {
            assert_eq!(serde_json::to_string(&modal).unwrap(), expected);
        }
    }
}
