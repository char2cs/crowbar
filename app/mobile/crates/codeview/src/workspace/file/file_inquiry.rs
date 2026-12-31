use sheet::{Alert, Button, Field, Role};
use sidebar::{Editing, FileDialog, NewEntry, PathText, PendingFile};

use crate::workspace::question::asking::{AGREE, CANCEL, button};

#[derive(Debug, Clone)]
pub(crate) enum FileInquiry {
    Name(Editing),
    Dialog(FileDialog),
    Pending(PendingFile),
}

impl FileInquiry {
    pub(crate) fn alert(
        &self,
        id: String,
    ) -> Alert {
        Alert {
            id,
            title: self.title().to_owned(),
            message: self.message(),
            field: self.field(),
            buttons: self.buttons(),
        }
    }

    const fn is_told_only(&self) -> bool {
        matches!(self, Self::Dialog(FileDialog::Properties(_)))
    }

    fn title(&self) -> &'static str {
        match self {
            Self::Name(Editing::Creating { entry, .. }) => match entry {
                NewEntry::File => "New File",
                NewEntry::Folder => "New Folder",
            },
            Self::Name(_) => "Rename",
            Self::Dialog(dialog) => dialog.title(),
            Self::Pending(pending) => pending.title(),
        }
    }

    fn message(&self) -> Option<String> {
        match self {
            Self::Name(_) => None,
            Self::Dialog(FileDialog::Properties(of)) => {
                Some(format!("{}\n{}\nType: {}", of.file_name, of.path, of.kind))
            },
            Self::Dialog(dialog) => dialog.question(),
            Self::Pending(pending) => Some(pending.message()),
        }
    }

    fn field(&self) -> Option<Field> {
        let Self::Name(editing) = self else {
            return None;
        };
        match editing {
            Editing::RenamingFile(path) => Some(Field {
                text: PathText::new(path).base().to_owned(),
                placeholder: None,
            }),
            Editing::Creating { entry, .. } => Some(Field {
                text: String::new(),
                placeholder: Some(entry.placeholder().to_owned()),
            }),
            Editing::Nothing | Editing::Renaming(_) | Editing::RenamingProject(_) => None,
        }
    }

    fn buttons(&self) -> Vec<Button> {
        if self.is_told_only() {
            return vec![button(CANCEL, "Close", Role::Cancel)];
        }
        let (title, role) = self.agreement();
        vec![
            button(CANCEL, "Cancel", Role::Cancel),
            button(AGREE, title, role),
        ]
    }

    fn agreement(&self) -> (&'static str, Role) {
        match self {
            Self::Name(Editing::Creating { .. }) => ("Create", Role::Main),
            Self::Name(_) => ("Rename", Role::Main),
            Self::Dialog(_) => ("Delete", Role::Dangerous),
            Self::Pending(pending) if pending.destroys() => {
                (pending.confirm_label(), Role::Dangerous)
            },
            Self::Pending(pending) => (pending.confirm_label(), Role::Main),
        }
    }
}

#[cfg(test)]
mod tests {
    use sidebar::FileProperties;

    use super::*;

    fn path() -> String {
        "src/a.rs".to_owned()
    }

    fn overwriting() -> FileInquiry {
        FileInquiry::Pending(PendingFile::Overwrite {
            path: ".env".to_owned(),
            target: ".env.local".to_owned(),
        })
    }

    fn creating(entry: NewEntry) -> FileInquiry {
        let dir = "src".to_owned();
        FileInquiry::Name(Editing::Creating { dir, entry })
    }

    fn deleting() -> FileInquiry {
        FileInquiry::Dialog(FileDialog::Delete {
            path: path(),
            is_dir: false,
        })
    }

    fn renaming() -> FileInquiry {
        FileInquiry::Name(Editing::RenamingFile(path()))
    }

    fn telling() -> FileInquiry {
        let properties = FileProperties::of(&path());
        FileInquiry::Dialog(FileDialog::Properties(properties))
    }

    #[test]
    fn what_destroys_is_marked_and_what_only_tells_has_nothing_to_agree_to() {
        let cases = [
            (renaming(), "Rename", Some(("Rename", Role::Main))),
            (
                creating(NewEntry::File),
                "New File",
                Some(("Create", Role::Main)),
            ),
            (deleting(), "Delete File", Some(("Delete", Role::Dangerous))),
            (
                overwriting(),
                "Overwrite Env File",
                Some(("Overwrite", Role::Dangerous)),
            ),
            (telling(), "Properties", None),
        ];
        for (inquiry, title, agreement) in cases {
            let alert = inquiry.alert("q".to_owned());
            assert_eq!(alert.title, title);
            let agreed = alert.buttons.get(1).map(|it| (it.title.as_str(), it.role));
            assert_eq!(agreed, agreement, "{title}");
        }
    }

    #[test]
    fn only_a_name_has_a_field_and_a_file_starts_with_the_one_it_has() {
        let cases = [
            (renaming(), Some(("a.rs", None))),
            (creating(NewEntry::Folder), Some(("", Some("folder-name")))),
            (deleting(), None),
            (telling(), None),
        ];
        for (inquiry, wanted) in cases {
            let alert = inquiry.alert("q".to_owned());
            let field = alert.field.as_ref();
            let field = field.map(|it| (it.text.as_str(), it.placeholder.as_deref()));
            assert_eq!(field, wanted, "{inquiry:?}");
        }
    }
}
