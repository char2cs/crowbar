use protocol::DocumentPath;
use ui::{ToastContent, ToastKind};

const SAVE_FAILED: &str = "Failed to save file";
const OUTSIDE: &str = "Definition is outside this workspace";
const CHANGED_ON_DISK: &str =
    "Your unsaved changes are kept. Saving will overwrite the on-disk version.";
const CROSSED: &str =
    "This edit replaced one made in another tab. Undo in the source view brings it back.";
const CREATES_AGAIN: &str = "Saving will create it again.";

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum FileNotice {
    SaveFailed { reason: String },
    ChangedOnDisk { name: String },
    Crossed { name: String },
    Gone { name: String },
    Renamed { name: String, why: &'static str },
    OutsideWorkspace { path: String },
    HeldElsewhere { path: DocumentPath },
}

impl FileNotice {
    #[must_use]
    pub fn content(self) -> ToastContent {
        match self {
            Self::SaveFailed { reason } => refusal(reason, SAVE_FAILED.to_owned()),
            Self::ChangedOnDisk { name } => {
                warning(CHANGED_ON_DISK, format!("{name} changed on disk"))
            },
            Self::Crossed { name } => warning(CROSSED, format!("{name} was edited in another tab")),
            Self::Gone { name } => refusal(
                CREATES_AGAIN.to_owned(),
                format!("{name} is gone from disk"),
            ),
            Self::Renamed { name, why } => refusal(why.to_owned(), format!("{name} was renamed")),
            Self::OutsideWorkspace { path } => refusal(path, OUTSIDE.to_owned()),
            Self::HeldElsewhere { path } => {
                let name = file_name(&path);
                ToastContent::new(
                    ToastKind::Error,
                    format!("Save or discard changes in {name} first"),
                )
            },
        }
    }
}

#[must_use]
pub fn name_taken(path: &DocumentPath) -> String {
    format!("{} already exists", file_name(path))
}

fn file_name(path: &DocumentPath) -> &str {
    path.as_str().rsplit('/').next().unwrap_or(path.as_str())
}

fn refusal(
    reason: String,
    title: String,
) -> ToastContent {
    ToastContent::new(ToastKind::Error, reason).titled(title)
}

fn warning(
    reason: &'static str,
    title: String,
) -> ToastContent {
    ToastContent::new(ToastKind::Warning, reason).titled(title)
}

#[cfg(test)]
mod tests {
    use super::*;

    const NAME: &str = "a.rs";

    #[test]
    fn what_happened_to_a_file_is_told_by_its_name() {
        let name = || NAME.to_owned();
        let changed = FileNotice::ChangedOnDisk { name: name() };
        let crossed = FileNotice::Crossed { name: name() };
        let gone = FileNotice::Gone { name: name() };
        let renamed = FileNotice::Renamed {
            name: name(),
            why: "it is open twice",
        };
        let cases = [
            (
                changed,
                warning(CHANGED_ON_DISK, "a.rs changed on disk".to_owned()),
            ),
            (
                crossed,
                warning(CROSSED, "a.rs was edited in another tab".to_owned()),
            ),
            (
                gone,
                refusal(
                    CREATES_AGAIN.to_owned(),
                    "a.rs is gone from disk".to_owned(),
                ),
            ),
            (
                renamed,
                refusal("it is open twice".to_owned(), "a.rs was renamed".to_owned()),
            ),
        ];
        for (notice, expected) in cases {
            assert_eq!(notice.clone().content(), expected, "{notice:?}");
        }
    }

    #[test]
    fn a_refused_act_says_what_stands_in_its_way() {
        let path = DocumentPath::new("src/a.rs").unwrap();
        assert_eq!(name_taken(&path), "a.rs already exists");
        let failed = FileNotice::SaveFailed {
            reason: "disk full".to_owned(),
        };
        let outside = FileNotice::OutsideWorkspace {
            path: "/usr/a.rs".to_owned(),
        };
        let held = FileNotice::HeldElsewhere { path };
        let first = "Save or discard changes in a.rs first";
        let cases = [
            (
                failed,
                refusal("disk full".to_owned(), "Failed to save file".to_owned()),
            ),
            (outside, refusal("/usr/a.rs".to_owned(), OUTSIDE.to_owned())),
            (held, ToastContent::new(ToastKind::Error, first)),
        ];
        for (notice, expected) in cases {
            assert_eq!(notice.clone().content(), expected, "{notice:?}");
        }
    }
}
