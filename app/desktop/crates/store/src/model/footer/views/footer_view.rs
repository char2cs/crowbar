use serde::Deserialize;

use crate::footer::views::field_view::FieldView;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub struct FooterView {
    pub fields: Vec<FieldView>,
    pub submit: String,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_footer_decodes_its_fields_and_submit_action() {
        let footer: FooterView = serde_json::from_str(
            r#"{"fields":[{"id":"name","label":"Name","kind":"text","required":false}],"submit":"git.new-thread"}"#,
        )
        .unwrap();
        assert_eq!(footer.submit, "git.new-thread");
        assert_eq!(footer.fields[0].id, "name");
    }
}
