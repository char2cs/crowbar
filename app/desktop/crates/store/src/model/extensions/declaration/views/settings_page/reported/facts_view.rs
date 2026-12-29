use serde::Deserialize;

use crate::extensions::declaration::views::settings_page::reported::fact_view::FactView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct FactsView {
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub rows: Vec<FactView>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn facts_decode_with_their_title_and_rows_in_order() {
        let facts: FactsView = serde_json::from_str(
            r#"{"title":"Programs","rows":[{"label":"One","value":"1"},{"label":"Two","value":"2"}]}"#,
        )
        .unwrap();
        let labels: Vec<&str> = facts.rows.iter().map(|row| row.label.as_str()).collect();
        assert_eq!(
            (facts.title.as_str(), labels),
            ("Programs", vec!["One", "Two"])
        );
        let bare: FactsView = serde_json::from_str("{}").unwrap();
        assert!(bare.title.is_empty() && bare.rows.is_empty());
    }
}
