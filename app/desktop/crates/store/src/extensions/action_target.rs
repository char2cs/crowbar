use serde_json::{Map, Value, json};

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct ActionTarget {
    pub space: Option<String>,
    pub folder: Option<String>,
    pub thread: Option<String>,
}

impl ActionTarget {
    pub(crate) fn write(
        &self,
        body: &mut Map<String, Value>,
    ) {
        let fields = [
            ("spaceId", &self.space),
            ("folderId", &self.folder),
            ("threadId", &self.thread),
        ];
        let named = fields
            .into_iter()
            .filter_map(|(key, id)| id.as_ref().map(|id| (key, id)));
        for (key, id) in named {
            body.insert(key.to_owned(), json!(id));
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn written(target: &ActionTarget) -> Value {
        let mut body = Map::new();
        target.write(&mut body);
        Value::Object(body)
    }

    #[test]
    fn only_the_ids_a_target_names_are_written() {
        let cases = [
            (ActionTarget::default(), json!({})),
            (
                ActionTarget {
                    space: Some("p".into()),
                    folder: Some("f".into()),
                    thread: None,
                },
                json!({"spaceId": "p", "folderId": "f"}),
            ),
            (
                ActionTarget {
                    space: Some("p".into()),
                    folder: None,
                    thread: Some("t".into()),
                },
                json!({"spaceId": "p", "threadId": "t"}),
            ),
        ];
        for (target, body) in cases {
            assert_eq!(written(&target), body);
        }
    }
}
