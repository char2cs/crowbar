use daemonapi::Call;
use serde_json::{Map, Value, json};

use crate::extensions::invocation::actions::request::action_origin::ActionOrigin;
use crate::extensions::invocation::actions::request::action_target::ActionTarget;

#[derive(Debug, Clone, PartialEq)]
pub struct ActionCall {
    pub extension: String,
    pub action: String,
    pub values: Option<Value>,
    pub origin: ActionOrigin,
    pub target: ActionTarget,
    pub operation: Option<String>,
    pub consent: Option<String>,
    pub resume_consent: Option<String>,
}

impl ActionCall {
    fn write_consents(
        &self,
        body: &mut Map<String, Value>,
    ) {
        let consents = [
            ("consent", &self.consent),
            ("resumeConsent", &self.resume_consent),
        ];
        let given = consents
            .into_iter()
            .filter_map(|(key, consent)| consent.as_ref().map(|consent| (key, consent)));
        for (key, consent) in given {
            body.insert(key.to_owned(), json!(consent));
        }
    }

    pub fn call(&self) -> Call {
        let mut body = Map::new();
        body.insert("id".to_owned(), json!(self.action));
        body.insert("origin".to_owned(), json!(self.origin.wire()));
        if let Some(values) = &self.values {
            body.insert("values".to_owned(), values.clone());
        }
        self.write_consents(&mut body);
        self.target.write(&mut body);
        let call =
            Call::post(format!("/v1/ext/{}/action", self.extension)).json(Value::Object(body));
        match &self.operation {
            Some(operation) => call.idempotent(operation),
            None => call,
        }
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
            operation: None,
            consent: None,
            resume_consent: None,
        }
    }

    #[test]
    fn a_stored_run_carries_its_operation_as_the_key_and_both_consents() {
        let call = ActionCall {
            operation: Some("op-1".into()),
            consent: Some("discard-work-at-risk".into()),
            resume_consent: Some("keep-work-at-risk".into()),
            ..action(None, ActionOrigin::User)
        }
        .call();
        let key = ("idempotency-key".to_owned(), "op-1".to_owned());
        assert!(call.headers.contains(&key));
        assert_eq!(
            call.body,
            Some(json!({
                "id": "git.diff", "origin": "user",
                "consent": "discard-work-at-risk", "resumeConsent": "keep-work-at-risk"
            }))
        );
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
