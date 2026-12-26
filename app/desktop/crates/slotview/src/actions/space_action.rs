use serde_json::Value;

use crate::Action;

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct SpaceAction {
    pub action: Action,
    directory: Option<(String, String)>,
}

impl SpaceAction {
    pub fn read_all(json: &str) -> Result<Vec<Self>, serde_json::Error> {
        let entries: Vec<Value> = serde_json::from_str(json)?;
        Ok(entries
            .into_iter()
            .filter_map(|entry| Self::read(&entry))
            .collect())
    }

    #[must_use]
    pub fn of_extension(
        self,
        id: &str,
        name: &str,
    ) -> Self {
        Self {
            action: self.action.of_extension(id, name),
            ..self
        }
    }

    pub fn directory_prompt(&self) -> Option<(&str, &str)> {
        let (title, submit) = self.directory.as_ref()?;
        Some((title, submit))
    }

    pub fn actions(declared: &[Self]) -> Vec<Action> {
        declared.iter().map(|item| item.action.clone()).collect()
    }

    fn read(entry: &Value) -> Option<Self> {
        let action: Action = serde_json::from_value(entry.clone()).ok()?;
        let text = |field: &str| {
            entry
                .pointer(&format!("/input/directory/{field}"))
                .and_then(Value::as_str)
                .map(str::to_owned)
        };
        let directory = text("title").zip(text("submit"));
        Some(Self { action, directory })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const DECLARED: &str = r#"[
        {"id":"git.add-repo","placement":"menu","on":"always","label":"Import a Repo…",
         "order":"before:new-folder",
         "input":{"directory":{"title":"Add repository","submit":"Add repository"}}},
        {"id":"git.plain","placement":"menu","on":"always","label":"Plain","input":{}},
        {"id":"git.bad-input","placement":"menu","on":"always","label":"Bad","input":{"directory":{"title":"T"}}},
        {"id":"git.bad","placement":"menu","on":"sometimes","label":"Bad"}
    ]"#;

    #[test]
    fn declared_items_keep_their_directory_prompt_and_order() {
        let items = SpaceAction::read_all(DECLARED).unwrap_or_default();
        let facts: Vec<_> = items
            .iter()
            .map(|item| {
                (
                    item.action.id.as_str(),
                    item.directory_prompt(),
                    item.action.order.as_deref(),
                )
            })
            .collect();
        let expected = [
            (
                "git.add-repo",
                Some(("Add repository", "Add repository")),
                Some("before:new-folder"),
            ),
            ("git.plain", None, None),
            ("git.bad-input", None, None),
        ];
        assert_eq!(facts, expected);
    }

    #[test]
    fn an_item_names_its_extension_and_unwraps_to_its_action() {
        let items: Vec<SpaceAction> = SpaceAction::read_all(DECLARED)
            .unwrap_or_default()
            .into_iter()
            .map(|item| item.of_extension("git", "Git"))
            .collect();
        let actions = SpaceAction::actions(&items);
        let named: Vec<&str> = actions
            .iter()
            .map(|action| action.extension_name.as_str())
            .collect();
        assert_eq!(named, ["Git", "Git", "Git"]);
        assert!(SpaceAction::read_all("{}").is_err(), "not a list");
    }
}
