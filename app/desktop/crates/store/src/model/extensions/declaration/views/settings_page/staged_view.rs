use serde::Deserialize;

use crate::extensions::declaration::permissions::add_view::AddView;
use crate::extensions::declaration::views::placement::tool_view::ToolView;

#[derive(Debug, Clone, Default, PartialEq, Deserialize)]
pub(crate) struct StagedView {
    #[serde(default)]
    pub version: String,
    #[serde(default)]
    pub adds: Vec<AddView>,
    #[serde(default)]
    pub tools: Vec<ToolView>,
    #[serde(default)]
    pub grants: Vec<String>,
    #[serde(default)]
    pub templates: Vec<String>,
    #[serde(default)]
    pub review: String,
    #[serde(skip)]
    pub refused: Option<String>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_update_decodes_what_is_new_with_the_rest_left_out() {
        let bare: StagedView = serde_json::from_str("{}").unwrap();
        assert_eq!(bare, StagedView::default());
        let full: StagedView = serde_json::from_str(
            r#"{"version":"2","adds":[{"kind":"command","title":"Go"}],"tools":[{"name":"run"}],"grants":["mcp"],"templates":["rm"]}"#,
        )
        .unwrap();
        assert_eq!(
            (full.adds.len(), full.tools.len(), full.refused),
            (1, 1, None)
        );
        assert_eq!(
            (full.grants, full.templates),
            (vec!["mcp".to_owned()], vec!["rm".to_owned()])
        );
    }
}
