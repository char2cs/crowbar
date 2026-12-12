use serde::Deserialize;
use serde_json::{Map, Value, json};
use slotview::{Action, SpaceAction};

use crate::extensions::action_input::ActionInput;
use crate::extensions::confirm_decl::ConfirmDecl;
use crate::extensions::opens_decl::OpensDecl;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ActionDecl {
    pub id: String,
    #[serde(default)]
    pub surface: String,
    #[serde(default)]
    pub placement: String,
    #[serde(default)]
    pub label: String,
    #[serde(default)]
    pub icon: String,
    #[serde(default)]
    pub tooltip: String,
    #[serde(default)]
    pub order: String,
    #[serde(default)]
    pub parent: String,
    #[serde(default)]
    pub on: String,
    #[serde(default)]
    pub input: Option<ActionInput>,
    #[serde(default)]
    pub hold: bool,
    #[serde(default)]
    pub retry: bool,
    #[serde(default)]
    pub opens: Option<OpensDecl>,
    #[serde(default)]
    pub confirm: Option<ConfirmDecl>,
}

const SPACE_SURFACE: &str = "space";
const ROW_SURFACE: &str = "row";

impl ActionDecl {
    pub fn space_item(
        &self,
        extension: (&str, &str),
    ) -> Option<SpaceAction> {
        if self.surface != SPACE_SURFACE {
            return None;
        }
        let mut item = self.item();
        if let Some(directory) = self
            .input
            .as_ref()
            .and_then(|input| input.directory.as_ref())
        {
            item.insert("input".to_owned(), json!({ "directory": directory }));
        }
        let declared = SpaceAction::read_all(&Value::Array(vec![Value::Object(item)]).to_string());
        let (id, name) = extension;
        declared.ok()?.pop().map(|item| item.of_extension(id, name))
    }

    pub fn row_item(
        &self,
        extension: (&str, &str),
    ) -> Option<Action> {
        if self.surface != ROW_SURFACE {
            return None;
        }
        let declared =
            Action::read_all(&Value::Array(vec![Value::Object(self.item())]).to_string());
        let (id, name) = extension;
        declared.ok()?.pop().map(|item| item.of_extension(id, name))
    }

    fn item(&self) -> Map<String, Value> {
        let mut item = Map::new();
        let texts = [
            ("id", &self.id),
            ("placement", &self.placement),
            ("on", &self.on),
            ("label", &self.label),
            ("icon", &self.icon),
            ("tooltip", &self.tooltip),
            ("order", &self.order),
            ("parent", &self.parent),
        ];
        for (key, text) in texts.into_iter().filter(|(_, text)| !text.is_empty()) {
            item.insert(key.to_owned(), json!(text));
        }
        if let Some(confirm) = &self.confirm {
            item.insert("confirm".to_owned(), json!(confirm));
        }
        item
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn decl(value: Value) -> ActionDecl {
        serde_json::from_value(value).unwrap()
    }

    #[test]
    fn a_declared_item_keeps_its_order_prompt_and_extension() {
        let item = decl(json!({
            "id": "git.add-repo", "surface": "space", "placement": "menu", "on": "always",
            "label": "Import a Repo…", "order": "before:new-folder",
            "input": {"directory": {"title": "Add repository", "submit": "Add"}}
        }))
        .space_item(("git", "Git"))
        .unwrap();
        assert_eq!(item.directory_prompt(), Some(("Add repository", "Add")));
        assert_eq!(item.action.order.as_deref(), Some("before:new-folder"));
        assert_eq!(item.action.extension_name, "Git");
        let row = decl(json!({
            "id": "git.lock", "surface": "row", "placement": "menu", "on": "stated",
            "label": "Lock", "parent": "git.more"
        }))
        .row_item(("git", "Git"))
        .unwrap();
        assert_eq!(row.parent.as_deref(), Some("git.more"));
        assert_eq!(row.extension_name, "Git");
    }

    #[test]
    fn an_item_belongs_only_to_its_own_surface() {
        let cases = [
            ("space", "menu", true, false),
            ("row", "menu", false, true),
            ("space", "sometimes", false, false),
            ("row", "sometimes", false, false),
        ];
        for (surface, placement, space, row) in cases {
            let item = decl(
                json!({"id": "a", "surface": surface, "placement": placement, "on": "always"}),
            );
            let found = (
                item.space_item(("git", "Git")).is_some(),
                item.row_item(("git", "Git")).is_some(),
            );
            assert_eq!(found, (space, row), "{surface} {placement}");
        }
    }
}
