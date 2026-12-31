use std::path::{Path, PathBuf};

use sheet::Frame;

pub(crate) struct Shared {
    folder: PathBuf,
    pub(crate) asked: Option<(String, Frame)>,
}

impl Shared {
    pub(crate) const fn into_folder(folder: PathBuf) -> Self {
        Self {
            folder,
            asked: None,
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
        Some(asked.1)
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
