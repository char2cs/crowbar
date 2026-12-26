use daemonapi::Frame;

use crate::footer::asking::mode::Mode;

const SLOT: &str = "new-thread.footer";
const SLOT_CHANGED: &str = "slot.changed";
const SCOPE_KIND: &str = "space";

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Question {
    space: String,
    folder: String,
    mode: Mode,
}

fn scope_of(space: &str) -> String {
    format!("{SCOPE_KIND}:{space}")
}

fn escaped(value: &str) -> String {
    value
        .bytes()
        .map(|byte| match byte {
            byte if byte.is_ascii_alphanumeric() || b"-._~".contains(&byte) => {
                char::from(byte).to_string()
            },
            byte => format!("%{byte:02X}"),
        })
        .collect()
}

impl Question {
    pub(crate) fn new(
        space: &str,
        folder: &str,
        mode: Mode,
    ) -> Self {
        Self {
            space: space.to_owned(),
            folder: folder.to_owned(),
            mode,
        }
    }

    pub(crate) fn space(&self) -> &str {
        &self.space
    }

    pub(crate) fn hears(
        &self,
        frame: &Frame,
    ) -> bool {
        matches!(
            frame,
            Frame::Signal { scope, kind, .. }
                if *scope == scope_of(&self.space) && kind == SLOT_CHANGED
        )
    }

    pub(crate) fn path(&self) -> String {
        format!(
            "/v1/slots/{SLOT}?space={}&folder={}&mode={}",
            escaped(&self.space),
            escaped(&self.folder),
            self.mode.as_str()
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_path_carries_the_space_the_parent_and_the_mode() {
        let cases = [
            (
                Question::new("s1", "f1", Mode::New),
                "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new",
            ),
            (
                Question::new("s 1", "a&b/c", Mode::Import),
                "/v1/slots/new-thread.footer?space=s%201&folder=a%26b%2Fc&mode=import",
            ),
        ];
        for (question, path) in cases {
            assert_eq!(question.path(), path);
        }
    }

    #[test]
    fn only_a_slot_change_in_its_own_space_is_heard() {
        let cases = [
            (
                r#"{"t":"signal","scope":"space:s1","kind":"slot.changed"}"#,
                true,
            ),
            (
                r#"{"t":"signal","scope":"space:s2","kind":"slot.changed"}"#,
                false,
            ),
            (
                r#"{"t":"signal","scope":"space:s1","kind":"decorations.changed"}"#,
                false,
            ),
            (r#"{"t":"synced","scope":"space:s1"}"#, false),
        ];
        let question = Question::new("s1", "f1", Mode::New);
        for (text, expected) in cases {
            let frame = Frame::decode(text).unwrap();
            assert_eq!(question.hears(&frame), expected, "{text}");
        }
    }
}
