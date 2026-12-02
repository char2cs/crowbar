use crate::shell::{ChangedFile, GitStatus};

const PER_FOLDER: usize = 100;
const STATUSES: [GitStatus; 3] = [GitStatus::Modified, GitStatus::Added, GitStatus::Deleted];

pub(super) fn files(count: usize) -> Vec<ChangedFile> {
    (0..count)
        .zip(STATUSES.iter().cycle())
        .map(|(nth, status)| ChangedFile {
            path: format!("pkg{:06}/file{nth:07}.rs", nth / PER_FOLDER),
            status: *status,
            added: 1,
            deleted: 0,
            ..ChangedFile::default()
        })
        .collect()
}
