use std::path::PathBuf;

use sheet::{Add, Button, File, FileState, Icon, Opens, PickedFile, Role, Sheet, Source};
use ui::IconName;

use crate::look::button::{AGREE, button};

const TITLE: &str = "Upload File";
const SEND: &str = "Upload";

#[derive(Debug)]
pub(crate) struct Upload {
    pub(crate) folder: String,
    pub(crate) files: Vec<PickedFile>,
}

impl Upload {
    pub(crate) const fn into_folder(folder: String) -> Self {
        Self {
            folder,
            files: Vec::new(),
        }
    }

    pub(crate) fn leave_out(
        &mut self,
        file: &str,
    ) {
        self.files.retain(|picked| picked.path != file);
    }

    pub(crate) fn paths(&self) -> Vec<PathBuf> {
        let paths = self.files.iter().map(|file| PathBuf::from(&file.path));
        paths.collect()
    }

    fn agreement(&self) -> Button {
        Button {
            enabled: !self.files.is_empty(),
            ..button(AGREE, SEND, Role::Main)
        }
    }

    pub(crate) fn sheet(&self) -> Sheet {
        let into = Some(self.folder.as_str()).filter(|folder| !folder.is_empty());
        Sheet::Add(Add {
            title: TITLE.to_owned(),
            note: into.map(|folder| format!("Into {folder}")),
            sources: vec![
                source("Files", IconName::Folder, Opens::Files),
                source("Photos", IconName::Images, Opens::Photos),
            ],
            files: self.files.iter().map(shown).collect(),
            hint: None,
            attach: self.agreement(),
        })
    }
}

fn source(
    title: &str,
    symbol: IconName,
    opens: Opens,
) -> Source {
    let name = format!("{symbol:?}");
    Source {
        id: title.to_owned(),
        title: title.to_owned(),
        icon: Some(Icon::Symbol { name }),
        opens,
    }
}

fn shown(file: &PickedFile) -> File {
    File {
        id: file.path.clone(),
        name: file.name.clone(),
        detail: None,
        state: FileState::Done,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn picked(name: &str) -> PickedFile {
        PickedFile {
            name: name.to_owned(),
            path: format!("/tmp/{name}"),
            mime: "text/plain".to_owned(),
            bytes: 1,
        }
    }

    fn shown_by(upload: &Upload) -> (Vec<String>, bool) {
        let Sheet::Add(add) = upload.sheet() else {
            return (Vec::new(), false);
        };
        let names = add.files.into_iter().map(|file| file.name);
        (names.collect(), add.attach.enabled)
    }

    #[test]
    fn each_place_to_pick_from_wears_an_icon_that_is_there() {
        let Sheet::Add(add) = Upload::into_folder(String::new()).sheet() else {
            unreachable!("files are added")
        };
        let icons = add.sources.into_iter().filter_map(|it| it.icon);
        let names = icons.map(|icon| match icon {
            Icon::Symbol { name } => name,
            Icon::Picture { data } => data,
        });
        let names: Vec<_> = names.collect();
        assert_eq!(names, ["Folder", "Images"], "as Swift finds the drawings");
    }

    #[test]
    fn only_picked_files_can_be_sent_and_one_can_be_left_out() {
        let mut upload = Upload::into_folder("src".to_owned());
        assert_eq!(shown_by(&upload), (Vec::new(), false));
        upload.files = vec![picked("a.txt"), picked("b.txt")];
        upload.leave_out("/tmp/a.txt");
        assert_eq!(shown_by(&upload), (vec!["b.txt".to_owned()], true));
        assert_eq!(upload.paths(), [PathBuf::from("/tmp/b.txt")]);
    }
}
