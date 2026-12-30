use serde::{Deserialize, Deserializer};
use serde_json::Value;

use crate::extensions::declaration::declared::command::condition::Condition;
use crate::extensions::invocation::actions::request::action_target::ActionTarget;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct When(Vec<Condition>);

impl When {
    #[must_use]
    pub fn admits(
        &self,
        target: &ActionTarget,
        stands_under: Option<&str>,
        extension: &str,
    ) -> bool {
        let own_thread = target.thread.is_some() && stands_under == Some(extension);
        self.lists(|condition| match condition {
            Condition::Anywhere => target.space.is_some(),
            Condition::Thread => target.thread.is_some(),
            Condition::Folder => target.folder.is_some(),
            Condition::OwnThread => own_thread,
            Condition::Unknown => false,
        })
    }

    #[must_use]
    pub fn in_threads(&self) -> bool {
        self.lists(|condition| matches!(condition, Condition::Anywhere | Condition::Thread))
    }

    #[must_use]
    pub fn on_folders(&self) -> bool {
        self.lists(|condition| matches!(condition, Condition::Anywhere | Condition::Folder))
    }

    fn lists(
        &self,
        holds: impl Fn(Condition) -> bool,
    ) -> bool {
        let unstated = [Condition::Anywhere];
        let listed = Some(self.0.as_slice()).filter(|listed| !listed.is_empty());
        listed.unwrap_or(&unstated).iter().copied().any(holds)
    }
}

impl<'de> Deserialize<'de> for When {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        let word = |item: &Value| item.as_str().map_or(Condition::Unknown, Condition::read);
        Ok(Self(match Value::deserialize(deserializer)? {
            Value::Null => Vec::new(),
            Value::Array(items) => items.iter().map(word).collect(),
            _ => vec![Condition::Unknown],
        }))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn when(json: &str) -> When {
        serde_json::from_str(json).unwrap()
    }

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

    type Rule = (
        &'static str,
        (Option<&'static str>, Option<&'static str>),
        bool,
    );

    #[test]
    fn a_when_admits_a_target_that_meets_any_listed_condition() {
        let bare = (None, None);
        let threaded = (Some("c"), None);
        let owning = (Some("c"), Some("f"));
        let cases: [Rule; 12] = [
            ("[]", bare, true),
            ("null", bare, true),
            (r#"["space"]"#, bare, true),
            (r#"["thread"]"#, bare, false),
            (r#"["thread"]"#, threaded, true),
            (r#"["folder"]"#, threaded, false),
            (r#"["folder"]"#, owning, true),
            (r#"["folder","thread"]"#, threaded, true),
            (r#"["moon"]"#, owning, false),
            (r#"["moon","thread"]"#, threaded, true),
            (r#"[7]"#, owning, false),
            (r#""thread""#, owning, false),
        ];
        for (declared, (thread, folder), admitted) in cases {
            let target = target(thread, folder);
            assert_eq!(
                when(declared).admits(&target, None, "dw"),
                admitted,
                "{declared} at {target:?}"
            );
        }
    }

    #[test]
    fn own_thread_is_a_thread_under_a_row_of_the_same_extension() {
        let cases = [
            (Some("c"), Some("dw"), true),
            (Some("c"), Some("git"), false),
            (Some("c"), None, false),
            (None, Some("dw"), false),
        ];
        for (thread, stands_under, admitted) in cases {
            let target = target(thread, Some("f"));
            let found = when(r#"["own-thread"]"#).admits(&target, stands_under, "dw");
            assert_eq!(found, admitted, "{thread:?} under {stands_under:?}");
        }
    }

    #[test]
    fn a_when_says_whether_it_reaches_threads_and_folders() {
        let cases = [
            ("[]", (true, true)),
            (r#"["any"]"#, (true, true)),
            (r#"["thread"]"#, (true, false)),
            (r#"["folder","own-thread"]"#, (false, true)),
            (r#"["own-thread"]"#, (false, false)),
        ];
        for (declared, reaches) in cases {
            let when = when(declared);
            assert_eq!(
                (when.in_threads(), when.on_folders()),
                reaches,
                "{declared}"
            );
        }
    }
}
