use sidebar::{
    ExtensionPanels, FileAccess, FileTreeViewSource, FilesSource, FolderSource, RowActions,
};

pub trait Folder:
    FilesSource + FileTreeViewSource + FolderSource + FileAccess + RowActions + ExtensionPanels
{
}

impl<T> Folder for T where
    T: FilesSource + FileTreeViewSource + FolderSource + FileAccess + RowActions + ExtensionPanels
{
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn what_the_store_shows_of_a_folder_is_a_folder() {
        fn is_one<T: Folder>() -> &'static str {
            std::any::type_name::<T>()
        }
        assert!(is_one::<store::SidebarView>().ends_with("SidebarView"));
    }
}
