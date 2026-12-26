use serde_json::{Map, Value, json};

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct ActionTarget {
    pub space: Option<String>,
    pub folder: Option<String>,
    pub thread: Option<String>,
}

impl ActionTarget {
    #[must_use]
    pub fn satisfies(
        &self,
        when: &str,
    ) -> bool {
        match when {
            "thread" => self.thread.is_some(),
            "folder" => self.folder.is_some(),
            _ => self.space.is_some(),
        }
    }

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

    type Rule = (&'static str, ActionTarget, bool);

    fn target(
        thread: Option<&str>,
        folder: Option<&str>,
    ) -> ActionTarget {
        ActionTarget {
            space: Some("p".into()),
            thread: thread.map(str::to_owned),
            folder: folder.map(str::to_owned),
        }
    }

    #[test]
    fn a_when_names_what_a_command_needs_to_be_offered() {
        let (bare, threaded) = (target(None, None), target(Some("c"), None));
        let owning = target(Some("c"), Some("f"));
        let cases: [Rule; 8] = [
            ("space", bare.clone(), true),
            ("thread", bare.clone(), false),
            ("thread", threaded.clone(), true),
            ("folder", bare.clone(), false),
            ("folder", threaded, false),
            ("folder", owning, true),
            ("", bare, true),
            ("space", ActionTarget::default(), false),
        ];
        for (when, target, offered) in cases {
            assert_eq!(target.satisfies(when), offered, "{when} {target:?}");
        }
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
