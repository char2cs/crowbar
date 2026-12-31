use sidebar::{ExtensionPanels, FileTreeViewSource, FilesSource, FolderSource, Sink};

pub trait Folder: FilesSource + FileTreeViewSource + FolderSource + ExtensionPanels + Sink {}

impl<T: FilesSource + FileTreeViewSource + FolderSource + ExtensionPanels + Sink> Folder for T {}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use sidebar::Command;

    use super::*;
    use crate::test_support::folder::{TestFolder, some_files};

    #[test]
    fn a_folder_lists_its_files_and_takes_orders() {
        let folder: Rc<dyn Folder> = Rc::new(TestFolder::new(some_files(), Vec::new()));
        let open = folder.files().len();
        folder
            .dispatch(Command::ToggleDirectory("src".to_owned()))
            .unwrap();
        assert_eq!(folder.files().len(), open - 1);
    }
}
