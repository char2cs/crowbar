use crate::backend::desktop::file_choosing::{ChosenFiles, FileChoosing};
use crate::backend::native::macos::appkit_platform::AppkitPlatform;
use crate::dialog::chooser::FileChoice;
use crate::error::{Error, Result};
use crate::hosted_page::view::ParentWindow;

fn refused() -> Error {
    Error::UnsupportedParent("macOS files are chosen through gpui's NSOpenPanel")
}

impl FileChoosing for AppkitPlatform {
    fn choose_files(
        &self,
        _parent: ParentWindow,
        _choice: FileChoice,
        _answer: ChosenFiles,
    ) -> Result<()> {
        Err(refused())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_backend_leaves_choosing_files_to_gpui() {
        assert!(matches!(refused(), Error::UnsupportedParent(_)));
    }
}
