use daemonapi::Call;
use serde_json::{Value, json};

#[derive(Debug, Clone, PartialEq)]
pub enum Command {
    Enable(String),
    Disable(String),
    Uninstall(String),
    Restart(String),
    Accept(String),
    Approve {
        extension: String,
        capability: String,
    },
    Revoke {
        extension: String,
        capability: String,
    },
    PutSetting {
        key: String,
        value: Value,
        space: Option<String>,
    },
}

impl Command {
    pub(crate) fn extension(&self) -> Option<&str> {
        match self {
            Self::Enable(id)
            | Self::Disable(id)
            | Self::Uninstall(id)
            | Self::Restart(id)
            | Self::Accept(id) => Some(id),
            Self::Approve { extension, .. } | Self::Revoke { extension, .. } => Some(extension),
            Self::PutSetting { .. } => None,
        }
    }

    pub(crate) fn call(
        &self,
        operation: &str,
    ) -> Call {
        let call = match self {
            Self::Enable(id) => Call::post(format!("/v1/extensions/{id}/enable")),
            Self::Disable(id) => Call::post(format!("/v1/extensions/{id}/disable")),
            Self::Restart(id) => Call::post(format!("/v1/extensions/{id}/restart")),
            Self::Accept(id) => Call::post(format!("/v1/extensions/{id}/accept")),
            Self::Uninstall(id) => Call::delete(format!("/v1/extensions/{id}")),
            Self::Approve {
                extension,
                capability,
            } => Call::post("/v1/permissions")
                .json(json!({"extension": extension, "grant": capability})),
            Self::Revoke {
                extension,
                capability,
            } => {
                let grant = capability.replace('/', "%2F");
                Call::delete(format!("/v1/permissions/{extension}:{grant}"))
            },
            Self::PutSetting { key, value, space } => {
                Call::put(format!("/v1/settings/{key}")).json(setting_body(value, space.as_deref()))
            },
        };
        call.idempotent(operation)
    }
}

fn setting_body(
    value: &Value,
    space: Option<&str>,
) -> Value {
    match space {
        Some(space) => json!({"value": value, "space": space}),
        None => json!({"value": value}),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (Command, &'static str, &'static str, Option<Value>);

    fn id(text: &str) -> String {
        text.to_owned()
    }

    fn put(
        value: Value,
        space: Option<&str>,
    ) -> Command {
        Command::PutSetting {
            key: id("git.x"),
            value,
            space: space.map(id),
        }
    }

    fn grant(extension: &str) -> (String, String) {
        (id(extension), id("agents:start"))
    }

    fn switches() -> Vec<Case> {
        vec![
            (
                Command::Enable(id("git")),
                "POST",
                "/v1/extensions/git/enable",
                None,
            ),
            (
                Command::Disable(id("git")),
                "POST",
                "/v1/extensions/git/disable",
                None,
            ),
            (
                Command::Restart(id("git")),
                "POST",
                "/v1/extensions/git/restart",
                None,
            ),
            (
                Command::Accept(id("dw")),
                "POST",
                "/v1/extensions/dw/accept",
                None,
            ),
            (
                Command::Uninstall(id("dw")),
                "DELETE",
                "/v1/extensions/dw",
                None,
            ),
        ]
    }

    fn permissions() -> Vec<Case> {
        let (extension, capability) = grant("dw");
        let approve = Command::Approve {
            extension: extension.clone(),
            capability: capability.clone(),
        };
        let revoke = Command::Revoke {
            extension,
            capability,
        };
        let body = json!({"extension": "dw", "grant": "agents:start"});
        let nested = Command::Revoke {
            extension: id("dw"),
            capability: id("use:crowbar:forge/hosting"),
        };
        let one_segment = "/v1/permissions/dw:use:crowbar:forge%2Fhosting";
        vec![
            (approve, "POST", "/v1/permissions", Some(body)),
            (revoke, "DELETE", "/v1/permissions/dw:agents:start", None),
            (nested, "DELETE", one_segment, None),
        ]
    }

    fn settings() -> Vec<Case> {
        let path = "/v1/settings/git.x";
        let spaced = json!({"value": "a", "space": "s1"});
        vec![
            (
                put(json!(true), None),
                "PUT",
                path,
                Some(json!({"value": true})),
            ),
            (put(json!("a"), Some("s1")), "PUT", path, Some(spaced)),
        ]
    }

    #[test]
    fn each_command_is_one_call_carrying_its_operation_id() {
        let cases = [switches(), permissions(), settings()].concat();
        for (command, method, path, body) in cases {
            let call = command.call("op-1");
            assert_eq!((call.method, call.path.as_str()), (method, path));
            assert_eq!(call.body, body, "{path}");
            let key = ("idempotency-key".to_owned(), "op-1".to_owned());
            assert_eq!(call.headers, [key], "{path}");
        }
    }

    #[test]
    fn only_a_setting_belongs_to_no_extension() {
        let (extension, capability) = grant("dw");
        let approve = Command::Approve {
            extension,
            capability,
        };
        assert_eq!(Command::Enable(id("git")).extension(), Some("git"));
        assert_eq!(approve.extension(), Some("dw"));
        assert_eq!(put(json!(1), None).extension(), None);
    }
}
