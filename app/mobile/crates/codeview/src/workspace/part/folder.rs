use sidebar::{ExtensionPanels, FileTreeViewSource, FilesSource, FolderSource};

pub trait Folder: FilesSource + FileTreeViewSource + FolderSource + ExtensionPanels {}

impl<T: FilesSource + FileTreeViewSource + FolderSource + ExtensionPanels> Folder for T {}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use super::*;
    use crate::test_support::folder::{TestFolder, some_files};

    #[test]
    fn a_folder_lists_its_files_and_panels() {
        let folder: Rc<dyn Folder> = Rc::new(TestFolder::new(some_files(), Vec::new()));
        assert_eq!(folder.files().len(), some_files().len());
        assert_eq!(folder.extension_panels(), []);
    }
}
