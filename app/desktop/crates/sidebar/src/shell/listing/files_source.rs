use crate::shell::listing::file_row::FileRow;
use crate::shell::listing::file_tree_view::FileTreeView;

pub trait FilesSource {
    fn files(&self) -> Vec<FileRow>;
    fn workspace_root(&self) -> Option<String> {
        None
    }
    fn file_tree_view(&self) -> FileTreeView {
        FileTreeView::default()
    }
    fn files_stamp(&self) -> Option<u64> {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn the_demo_files_have_a_root() {
        let data = DemoShell::reference();
        assert!(data.files().len() > 1);
        assert_eq!(data.workspace_root().as_deref(), Some("/work/demo"));
        assert_eq!(data.file_tree_view(), FileTreeView::default());
        assert_eq!(data.files_stamp(), None);
    }

    #[test]
    fn a_demo_can_list_the_files_it_is_given() {
        let row = |nth: usize| FileRow {
            path: format!("f{nth}"),
            name: format!("f{nth}"),
            depth: 0,
            kind: crate::shell::listing::file_kind::FileKind::File,
            status: crate::shell::listing::git_status::GitStatus::Clean,
        };
        let data = DemoShell::reference().with_files((0..3).map(row).collect());
        let paths: Vec<_> = data.files().into_iter().map(|file| file.path).collect();
        assert_eq!(paths, ["f0", "f1", "f2"]);
    }
}
