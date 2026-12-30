const LISTED_NAMES: usize = 5;
const ASK_TO_SAVE: &str = "Do you want to save before closing?";
const UNSAVED: &str = "Unsaved Changes";
const CREATES_AGAIN: &str = "Saving creates it again with the text shown here.";

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum FileQuestion {
    Unsaved { names: Vec<String> },
    Reload { name: String },
    Recreate { name: String },
}

impl FileQuestion {
    #[must_use]
    pub fn title(&self) -> Option<String> {
        match self {
            Self::Unsaved { .. } => Some(UNSAVED.to_owned()),
            Self::Reload { .. } => None,
            Self::Recreate { name } => Some(format!("{name} is gone from disk")),
        }
    }

    #[must_use]
    pub fn message(&self) -> String {
        match self {
            Self::Unsaved { names } => unsaved(names),
            Self::Reload { name } => {
                format!("Discard unsaved changes to {name} and reload it from disk?")
            },
            Self::Recreate { .. } => CREATES_AGAIN.to_owned(),
        }
    }

    #[must_use]
    pub const fn agreement(&self) -> &'static str {
        match self {
            Self::Unsaved { .. } => "Save",
            Self::Reload { .. } => "OK",
            Self::Recreate { .. } => "Create It Again",
        }
    }
}

fn more_than_listed(names: &[String]) -> String {
    match names.len().saturating_sub(LISTED_NAMES) {
        0 => String::new(),
        more => format!(" and {more} more"),
    }
}

fn unsaved(names: &[String]) -> String {
    match names {
        [] => format!("Some files have unsaved changes. {ASK_TO_SAVE}"),
        [only] => format!("{only} has unsaved changes. {ASK_TO_SAVE}"),
        many => {
            let shown: Vec<&str> = many.iter().take(LISTED_NAMES).map(String::as_str).collect();
            let tail = more_than_listed(many);
            let count = many.len();
            format!(
                "{count} files have unsaved changes: {}{tail}. {ASK_TO_SAVE}",
                shown.join(", ")
            )
        },
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn unsaved_files(names: &[&str]) -> FileQuestion {
        FileQuestion::Unsaved {
            names: names.iter().map(ToString::to_string).collect(),
        }
    }

    #[test]
    fn each_question_names_its_files_and_what_agreeing_does() {
        let name = || "README.md".to_owned();
        let cases = [
            (
                unsaved_files(&["a.rs"]),
                Some("Unsaved Changes"),
                "a.rs has unsaved changes. Do you want to save before closing?",
                "Save",
            ),
            (
                unsaved_files(&["a.rs", "b.rs"]),
                Some("Unsaved Changes"),
                "2 files have unsaved changes: a.rs, b.rs. Do you want to save before closing?",
                "Save",
            ),
            (
                unsaved_files(&["1", "2", "3", "4", "5", "6", "7"]),
                Some("Unsaved Changes"),
                "7 files have unsaved changes: 1, 2, 3, 4, 5 and 2 more. Do you want to save before closing?",
                "Save",
            ),
            (
                FileQuestion::Reload { name: name() },
                None,
                "Discard unsaved changes to README.md and reload it from disk?",
                "OK",
            ),
            (
                FileQuestion::Recreate { name: name() },
                Some("README.md is gone from disk"),
                "Saving creates it again with the text shown here.",
                "Create It Again",
            ),
        ];
        for (question, title, message, agreement) in cases {
            assert_eq!(question.title().as_deref(), title, "{question:?}");
            assert_eq!(question.message(), message, "{question:?}");
            assert_eq!(question.agreement(), agreement, "{question:?}");
        }
    }
}
