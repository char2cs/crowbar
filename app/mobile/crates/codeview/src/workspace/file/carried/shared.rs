use std::path::{Path, PathBuf};

use sheet::Frame;
use store::Fetching;

pub(crate) struct Shared {
    folder: PathBuf,
    asked: Option<(String, Frame)>,
    fetching: Option<Fetching>,
}

impl Shared {
    pub(crate) const fn into_folder(folder: PathBuf) -> Self {
        Self {
            folder,
            asked: None,
            fetching: None,
        }
    }

    pub(crate) fn copy_of(
        &self,
        path: &str,
    ) -> Option<PathBuf> {
        let name = Path::new(path).file_name()?;
        Some(self.folder.join(name))
    }

    pub(crate) fn take(
        &mut self,
        path: &str,
    ) -> Option<Frame> {
        let asked = self.asked.take_if(|(asked, _)| asked == path)?;
        self.fetching = None;
        Some(asked.1)
    }

    pub(crate) fn ask(
        &mut self,
        path: &str,
        row: Frame,
    ) {
        self.asked = Some((path.to_owned(), row));
        self.fetching = None;
    }

    pub(crate) fn forget(&mut self) {
        self.asked = None;
        self.fetching = None;
    }

    pub(crate) fn fetch(
        &mut self,
        fetching: Fetching,
    ) {
        self.fetching = Some(fetching);
    }

    pub(crate) fn wants(
        &self,
        path: &str,
    ) -> bool {
        self.asked.as_ref().is_some_and(|(asked, _)| asked == path)
    }

    pub(crate) fn name_of(path: &str) -> &str {
        path.rsplit('/').next().unwrap_or(path)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_copy_lies_in_the_folder_under_its_own_name() {
        let shared = Shared::into_folder("/shared".into());
        let cases = [
            ("src/a.rs", Some("/shared/a.rs")),
            (".env", Some("/shared/.env")),
            ("../..", None),
        ];
        for (path, copy) in cases {
            assert_eq!(shared.copy_of(path), copy.map(PathBuf::from), "{path}");
        }
    }
}
