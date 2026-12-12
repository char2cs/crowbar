use serde_json::Value;
use slotview::SpaceAction;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum OwnerValues {
    Given(Value),
    Directory { title: String, submit: String },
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

    pub fn given(&self) -> Option<&Value> {
        match self {
            Self::Given(values) => Some(values),
            Self::Directory { .. } => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn only_values_already_collected_can_be_sent_to_the_owner() {
        let given = OwnerValues::Given(json!({"path": "/r"}));
        let asking = OwnerValues::Directory {
            title: "T".into(),
            submit: "S".into(),
        };
        assert_eq!(given.given(), Some(&json!({"path": "/r"})));
        assert_eq!(asking.given(), None);
        assert_eq!(OwnerValues::bare().given(), Some(&Value::Null));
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
