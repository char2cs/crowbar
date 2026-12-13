use serde_json::Value;
use slotview::SpaceAction;

use crate::shell::command::icon_choice::IconChoice;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum OwnerValues {
    Given(Value),
    Directory { title: String, submit: String },
    Icon(IconChoice),
}

impl OwnerValues {
    pub fn bare() -> Self {
        Self::Given(Value::Null)
    }

    pub fn asked_by(item: &SpaceAction) -> Self {
        match item.directory_prompt() {
            Some((title, submit)) => Self::Directory {
                title: title.to_owned(),
                submit: submit.to_owned(),
            },
            None => Self::Given(Value::Null),
        }
    }

    pub fn asks(&self) -> bool {
        matches!(self, Self::Directory { .. })
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn only_a_pending_directory_prompt_still_asks_the_user() {
        let given = OwnerValues::Given(json!({"path": "/r"}));
        let icon = OwnerValues::Icon(IconChoice::Source("forge".into()));
        let asking = OwnerValues::Directory {
            title: "T".into(),
            submit: "S".into(),
        };
        assert!(!given.asks() && !icon.asks());
        assert!(asking.asks());
        assert!(!OwnerValues::bare().asks());
    }

    #[test]
    fn an_item_asks_for_a_directory_only_when_it_declares_one() {
        let items = SpaceAction::read_all(
            r#"[
            {"id":"a","placement":"menu","on":"always","label":"A",
             "input":{"directory":{"title":"T","submit":"S"}}},
            {"id":"b","placement":"menu","on":"always","label":"B"}
        ]"#,
        )
        .unwrap_or_default();
        let asked: Vec<OwnerValues> = items.iter().map(OwnerValues::asked_by).collect();
        let wanted = [
            OwnerValues::Directory {
                title: "T".into(),
                submit: "S".into(),
            },
            OwnerValues::Given(Value::Null),
        ];
        assert_eq!(asked, wanted);
    }
}
