mod param;
mod wire;

use serde_json::Value;
use store::footer::Mode;

use self::param::Param;
use self::wire::Wire;
use crate::shell::dialogs::modal::modal_runner::Refusal;

pub(crate) type Then = Result<FollowUp, Refusal>;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum FollowUp {
    IdeTab {
        tab: String,
        params: Vec<(String, String)>,
    },
    NewThread {
        parent: String,
        mode: Mode,
    },
}

impl FollowUp {
    pub(crate) fn of(then: &Value) -> Then {
        let kind = then.get("kind").and_then(Value::as_str).unwrap_or("?");
        let refused = || Refusal::Unfollowable(kind.to_owned());
        let Ok(wire) = serde_json::from_value(then.clone()) else {
            return Err(refused());
        };
        match wire {
            Wire::OpenIdeTab { tab, params } => Ok(Self::IdeTab {
                tab,
                params: params.into_iter().map(Param::pair).collect(),
            }),
            Wire::OpenNewThread { parent, mode } => Ok(Self::NewThread {
                parent,
                mode: Mode::of(&mode).ok_or_else(refused)?,
            }),
            Wire::Other => Err(refused()),
        }
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn an_ide_tab_and_a_new_thread_follow_up_are_understood() {
        let cases = [
            (
                json!({"kind": "open-ide-tab", "tab": "review", "params": [{"id": "file", "value": "a.rs"}]}),
                FollowUp::IdeTab {
                    tab: "review".into(),
                    params: vec![("file".into(), "a.rs".into())],
                },
            ),
            (
                json!({"kind": "open-ide-tab", "tab": "review"}),
                FollowUp::IdeTab {
                    tab: "review".into(),
                    params: Vec::new(),
                },
            ),
            (
                json!({"kind": "open-new-thread", "parent": "f", "mode": "import"}),
                FollowUp::NewThread {
                    parent: "f".into(),
                    mode: Mode::Import,
                },
            ),
        ];
        for (then, wanted) in cases {
            assert_eq!(FollowUp::of(&then), Ok(wanted), "{then}");
        }
    }

    #[test]
    fn every_other_kind_and_every_malformed_follow_up_is_refused_by_name() {
        let cases = [
            (json!({"kind": "open-thread", "thread": "t"}), "open-thread"),
            (
                json!({"kind": "enter-folder", "folder": "f"}),
                "enter-folder",
            ),
            (
                json!({"kind": "reveal-folder", "folder": "f"}),
                "reveal-folder",
            ),
            (json!({"kind": "show-panel", "panel": "p"}), "show-panel"),
            (json!({"kind": "attach"}), "attach"),
            (json!({"kind": "open-ide-tab"}), "open-ide-tab"),
            (
                json!({"kind": "open-new-thread", "parent": "f", "mode": "clone"}),
                "open-new-thread",
            ),
            (json!("open-thread"), "?"),
        ];
        for (then, kind) in cases {
            let refused = FollowUp::of(&then);
            assert_eq!(
                refused,
                Err(Refusal::Unfollowable(kind.to_owned())),
                "{then}"
            );
        }
    }
}
