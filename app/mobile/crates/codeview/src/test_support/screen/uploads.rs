use sheet::{Add, Answer, PickedFile, Request, Sheet};

use crate::test_support::screen::Screen;

impl Screen<'_> {
    pub(crate) fn files_to_upload(&self) -> Vec<String> {
        let files = self.adding().files.into_iter();
        files.map(|file| file.name).collect()
    }

    pub(crate) fn add_files(
        &mut self,
        names: &[&str],
    ) {
        let files = names.iter().map(|name| PickedFile {
            name: (*name).to_owned(),
            path: format!("/tmp/{name}"),
            mime: "text/plain".to_owned(),
            bytes: 1,
        });
        let files = files.collect();
        self.answer(&Answer::AddFiles { files });
    }

    pub(crate) fn leave_out_file(
        &mut self,
        name: &str,
    ) {
        let files = self.adding().files;
        let file = files.into_iter().find(|file| file.name == name);
        let file = file.expect("it was picked").id;
        self.answer(&Answer::RemoveFile { file });
    }

    pub(crate) fn press_attach(&mut self) {
        self.answer(&Answer::Attach);
    }

    pub(crate) fn close_the_upload(&mut self) {
        let shown = self.asked(|request| match request {
            Request::Show { id, .. } => Some(id.clone()),
            _ => None,
        });
        let id = shown.expect("files are asked for");
        self.answer(&Answer::Closed { id });
    }

    pub(crate) fn dropped_files(&self) -> Vec<String> {
        let dropped = self.asked(|request| match request {
            Request::DropFiles { paths } => Some(paths.clone()),
            _ => None,
        });
        dropped.unwrap_or_default()
    }

    fn adding(&self) -> Add {
        let asked = self.asked(|request| match request {
            Request::Show {
                sheet: Sheet::Add(add),
                ..
            }
            | Request::Change {
                sheet: Sheet::Add(add),
                ..
            } => Some(add.clone()),
            _ => None,
        });
        asked.expect("files are asked for")
    }
}
