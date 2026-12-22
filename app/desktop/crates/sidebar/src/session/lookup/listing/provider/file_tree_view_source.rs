use crate::session::lookup::listing::file_tree_view::FileTreeView;

pub trait FileTreeViewSource {
    fn file_tree_view(&self) -> FileTreeView {
        FileTreeView::default()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    struct Plain;

    impl FileTreeViewSource for Plain {}

    #[test]
    fn a_source_that_says_nothing_shows_the_default_view() {
        assert_eq!(Plain.file_tree_view(), FileTreeView::default());
    }
}
