use crate::footer::mode::Mode;

const SLOT: &str = "new-thread.footer";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Question {
    space: String,
    folder: String,
    mode: Mode,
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
    pub fn new(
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

    pub fn space(&self) -> &str {
        &self.space
    }

    pub fn path(&self) -> String {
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
}
