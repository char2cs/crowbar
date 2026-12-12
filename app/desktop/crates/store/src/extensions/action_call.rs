use daemonapi::Call;
use serde_json::{Map, Value, json};

use crate::extensions::action_origin::ActionOrigin;
use crate::extensions::action_target::ActionTarget;

#[derive(Debug, Clone, PartialEq)]
pub struct ActionCall {
    pub extension: String,
    pub action: String,
    pub values: Option<Value>,
    pub origin: ActionOrigin,
    pub target: ActionTarget,
}

impl ActionCall {
    pub fn call(&self) -> Call {
        let mut body = Map::new();
        body.insert("id".to_owned(), json!(self.action));
        body.insert("origin".to_owned(), json!(self.origin.wire()));
        if let Some(values) = &self.values {
            body.insert("values".to_owned(), values.clone());
        }
        self.target.write(&mut body);
        Call::post(format!("/v1/ext/{}/action", self.extension)).json(Value::Object(body))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn action(
        values: Option<Value>,
        origin: ActionOrigin,
    ) -> ActionCall {
        ActionCall {
            extension: "git".to_owned(),
            action: "git.diff".to_owned(),
            values,
            origin,
            target: ActionTarget::default(),
        }
    }

    #[test]
    fn an_action_posts_to_its_extension_with_the_origin_the_shell_sets() {
        let cases = [
            (
                action(None, ActionOrigin::User),
                json!({"id": "git.diff", "origin": "user"}),
            ),
            (
                action(Some(json!({"path": "a.go"})), ActionOrigin::User),
                json!({"id": "git.diff", "origin": "user", "values": {"path": "a.go"}}),
            ),
            (
                action(None, ActionOrigin::Page),
                json!({"id": "git.diff", "origin": "page"}),
            ),
        ];
        for (action, body) in cases {
            let call = action.call();
            assert_eq!(call.method, "POST");
            assert_eq!(call.path, "/v1/ext/git/action");
            assert_eq!(call.body, Some(body));
        }
    }
}
