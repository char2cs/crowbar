use serde::Deserialize;
use serde_json::{Map, Value, json};
use slotview::SpaceAction;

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

impl ActionDecl {
    pub fn space_item(
        &self,
        extension: (&str, &str),
    ) -> Option<SpaceAction> {
        if self.surface != SPACE_SURFACE {
            return None;
        }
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
}

#[cfg(test)]
mod tests {
    use super::*;

    fn decl(value: Value) -> ActionDecl {
        serde_json::from_value(value).unwrap()
    }

    #[test]
    fn a_space_item_keeps_its_order_prompt_and_extension() {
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
    }

    #[test]
    fn other_surfaces_and_unreadable_items_are_not_space_items() {
        for value in [
            json!({"id": "a", "surface": "row", "placement": "menu", "on": "always"}),
            json!({"id": "a", "surface": "space", "placement": "sometimes", "on": "always"}),
        ] {
            assert!(
                decl(value.clone()).space_item(("git", "Git")).is_none(),
                "{value}"
            );
        }
    }
}
