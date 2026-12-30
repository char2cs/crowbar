use daemonapi::Call;
use serde_json::{Value, json};
use settings::ReviewPurpose;

#[derive(Debug, Clone, PartialEq)]
pub enum Command {
    Enable {
        extension: String,
        reviewed: String,
    },
    Disable(String),
    Uninstall(String),
    Restart(String),
    Accept {
        extension: String,
        reviewed: String,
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
            Self::Disable(id) | Self::Uninstall(id) | Self::Restart(id) => Some(id),
            Self::Enable { extension, .. } | Self::Accept { extension, .. } => Some(extension),
            Self::PutSetting { .. } => None,
        }
    }

    pub(crate) fn agreement(&self) -> Option<(&str, ReviewPurpose, &str)> {
        let (extension, purpose, reviewed) = match self {
            Self::Enable {
                extension,
                reviewed,
            } => (extension, ReviewPurpose::TurnOn, reviewed),
            Self::Accept {
                extension,
                reviewed,
            } => (extension, ReviewPurpose::Update, reviewed),
            _ => return None,
        };
        (!reviewed.is_empty()).then_some((extension, purpose, reviewed))
    }

    pub(crate) fn call(
        &self,
        operation: &str,
    ) -> Call {
        let call = match self {
            Self::Enable {
                extension,
                reviewed,
            } => agreed(format!("/v1/extensions/{extension}/enable"), reviewed),
            Self::Disable(id) => Call::post(format!("/v1/extensions/{id}/disable")),
            Self::Restart(id) => Call::post(format!("/v1/extensions/{id}/restart")),
            Self::Accept {
                extension,
                reviewed,
            } => agreed(format!("/v1/extensions/{extension}/accept"), reviewed),
            Self::Uninstall(id) => Call::delete(format!("/v1/extensions/{id}")),
            Self::PutSetting { key, value, space } => {
                Call::put(format!("/v1/settings/{key}")).json(setting_body(value, space.as_deref()))
            },
        };
        call.idempotent(operation)
    }
}

fn agreed(
    path: String,
    reviewed: &str,
) -> Call {
    let call = Call::post(path);
    if reviewed.is_empty() {
        return call;
    }
    call.json(json!({ "reviewed": reviewed }))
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

    fn switches() -> Vec<Case> {
        vec![
            (
                Command::Enable {
                    extension: id("git"),
                    reviewed: String::new(),
                },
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
                Command::Accept {
                    extension: id("dw"),
                    reviewed: String::new(),
                },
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

    fn agreements() -> Vec<Case> {
        let enable = Command::Enable {
            extension: id("dw"),
            reviewed: id("d1"),
        };
        let accept = Command::Accept {
            extension: id("dw"),
            reviewed: id("d2"),
        };
        vec![
            (
                enable,
                "POST",
                "/v1/extensions/dw/enable",
                Some(json!({"reviewed": "d1"})),
            ),
            (
                accept,
                "POST",
                "/v1/extensions/dw/accept",
                Some(json!({"reviewed": "d2"})),
            ),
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
        let cases = [switches(), agreements(), settings()].concat();
        for (command, method, path, body) in cases {
            let call = command.call("op-1");
            assert_eq!((call.method, call.path.as_str()), (method, path));
            assert_eq!(call.body, body, "{path}");
            let key = ("idempotency-key".to_owned(), "op-1".to_owned());
            assert_eq!(call.headers, [key], "{path}");
        }
    }

    #[test]
    fn only_an_answer_that_names_what_was_seen_is_an_agreement() {
        let enable = |reviewed: &str| Command::Enable {
            extension: id("dw"),
            reviewed: id(reviewed),
        };
        let seen = enable("d1");
        let agreement = Some(("dw", ReviewPurpose::TurnOn, "d1"));
        assert_eq!(seen.agreement(), agreement);
        assert_eq!(enable("").agreement(), None);
        assert_eq!(Command::Disable(id("dw")).agreement(), None);
    }

    #[test]
    fn only_a_setting_belongs_to_no_extension() {
        let enable = Command::Enable {
            extension: id("git"),
            reviewed: String::new(),
        };
        assert_eq!(enable.extension(), Some("git"));
        assert_eq!(Command::Disable(id("dw")).extension(), Some("dw"));
        assert_eq!(put(json!(1), None).extension(), None);
    }
}
