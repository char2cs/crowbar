use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub struct ChoiceView {
    pub value: String,
    pub label: String,
    #[serde(default)]
    pub icon: Option<String>,
    pub enabled: bool,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_choice_decodes_with_or_without_an_icon() {
        let choices: Vec<ChoiceView> = serde_json::from_str(
            r#"[{"value":"a","label":"A","enabled":true},{"value":"b","label":"B","icon":"x","enabled":false}]"#,
        )
        .unwrap();
        assert_eq!(choices[0].icon, None);
        assert_eq!(choices[1].icon.as_deref(), Some("x"));
        assert!(!choices[1].enabled);
    }
}
