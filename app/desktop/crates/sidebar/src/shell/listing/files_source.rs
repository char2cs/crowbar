use crate::shell::listing::file_row::FileRow;

pub trait FilesSource {
    fn files(&self) -> Vec<FileRow>;
    fn files_stamp(&self) -> Option<u64> {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn the_demo_files_carry_no_stamp() {
        let data = DemoShell::reference();
        assert!(data.files().len() > 1);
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
