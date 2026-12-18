use serde::Deserialize;

use crate::footer::views::choice_view::ChoiceView;
use crate::footer::views::show_if_view::ShowIfView;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct FieldView {
    pub id: String,
    pub label: String,
    pub kind: String,
    pub required: bool,
    #[serde(default)]
    pub default: Option<String>,
    #[serde(default)]
    pub placeholder: Option<String>,
    #[serde(default)]
    pub pattern: Option<String>,
    #[serde(default)]
    pub show_if: Option<ShowIfView>,
    #[serde(default)]
    pub toggle: Option<bool>,
    #[serde(default)]
    pub options: Vec<ChoiceView>,
    #[serde(default)]
    pub options_action: Option<String>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_field_decodes_from_the_engine_answer() {
        let field: FieldView = serde_json::from_str(
            r#"{"id":"where","label":"Where","kind":"select","required":true,"default":"worktree","showIf":{"field":"mode","value":"new"},"options":[{"value":"worktree","label":"This worktree","enabled":true}],"optionsAction":"git.branches"}"#,
        )
        .unwrap();
        assert_eq!(field.default.as_deref(), Some("worktree"));
        assert_eq!(
            field.show_if.map(|rule| rule.field).as_deref(),
            Some("mode")
        );
        assert_eq!(field.options.len(), 1);
        assert_eq!(field.options_action.as_deref(), Some("git.branches"));
        assert_eq!(field.toggle, None);
    }
}
