use crate::shell::git::changes::Changes;
use crate::shell::git::merge_box::MergeBox;

pub trait ChangesSource {
    fn changes(&self) -> Changes;
    fn merge_box(&self) -> Option<MergeBox> {
        None
    }
    fn changes_stamp(&self) -> Option<u64> {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn the_demo_workspace_has_changes_and_no_merge_box() {
        let data = DemoShell::reference();
        assert_eq!(data.changes().files.len(), 1);
        assert_eq!(data.merge_box(), None);
        assert_eq!(data.changes_stamp(), None);
    }

    #[test]
    fn a_demo_can_have_as_many_changed_files_as_asked_each_in_a_folder_of_a_hundred() {
        let files = DemoShell::reference()
            .with_changed_files(250)
            .changes()
            .files;
        assert_eq!(files.len(), 250);
        let folders: std::collections::BTreeSet<_> = files
            .iter()
            .filter_map(|file| file.path.split_once('/').map(|(folder, _)| folder))
            .collect();
        assert_eq!(folders.len(), 3);
        let unique: std::collections::BTreeSet<_> = files.iter().map(|file| &file.path).collect();
        assert_eq!(unique.len(), 250);
    }
}
