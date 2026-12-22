use std::fs::{File, Metadata};
use std::io;
use std::path::Path;

use crate::scheme::dropped::disk::disk_entry::DiskEntry;
use crate::scheme::dropped::disk::drop_disk::{DropDisk, Opened};

#[derive(Debug, Clone, Copy, Default)]
pub(crate) struct LocalDisk(());

impl DropDisk for LocalDisk {
    fn entry_at(
        &self,
        path: &Path,
    ) -> io::Result<DiskEntry> {
        std::fs::symlink_metadata(path).map(|meta| entry(&meta))
    }

    fn open(
        &self,
        path: &Path,
    ) -> io::Result<Opened> {
        let file = File::open(path)?;
        let entry = entry(&file.metadata()?);
        Ok((entry, Box::new(file)))
    }
}

fn entry(meta: &Metadata) -> DiskEntry {
    DiskEntry {
        identity: identity(meta),
        link: meta.is_symlink(),
        file: meta.is_file(),
        len: meta.len(),
    }
}

#[cfg(unix)]
fn identity(meta: &Metadata) -> (u64, u64) {
    use std::os::unix::fs::MetadataExt;
    (meta.dev(), meta.ino())
}

#[cfg(not(unix))]
fn identity(_: &Metadata) -> (u64, u64) {
    (0, 0)
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;
    use std::sync::Arc;

    use protocol::PaneId;

    use super::*;
    use crate::scheme::dropped::dropped_files::{DroppedFiles, MAX_READ_BYTES};
    use crate::scheme::dropped::read::refusal::Refusal;

    #[test]
    #[ignore = "real-infra: the disk adapter of dropped files: real files, directories and a size past the cap"]
    fn only_the_exact_dropped_path_of_a_plain_file_on_disk_within_the_limit_is_read() {
        let dir = tempfile::tempdir().unwrap();
        let inner = dir.path().join("inner");
        std::fs::create_dir(&inner).unwrap();
        let (kept, huge) = (inner.join("kept.txt"), dir.path().join("huge.bin"));
        std::fs::write(&kept, b"kept").unwrap();
        File::create(&huge)
            .unwrap()
            .set_len(MAX_READ_BYTES + 1)
            .unwrap();
        let files = DroppedFiles::new(Arc::new(LocalDisk::default()));
        let pane = PaneId::new("p1").unwrap();
        files.grant(&pane, &[kept.clone(), inner.clone(), huge.clone()]);
        let read = files.read(&pane, &kept, 4).ok();
        let refused = [(inner, 100), (kept, 3), (huge, u64::MAX)]
            .map(|(path, limit): (PathBuf, u64)| files.read(&pane, &path, limit).err());
        assert_eq!(read, Some(b"kept".to_vec()), "read whole");
        assert!(
            matches!(
                refused,
                [
                    Some(Refusal::NotAFile),
                    Some(Refusal::TooLarge),
                    Some(Refusal::TooLarge)
                ]
            ),
            "{refused:?}"
        );
    }

    #[cfg(unix)]
    #[test]
    #[ignore = "real-infra: the disk adapter of dropped files: a real symlink swapped in after the drop"]
    fn a_dropped_file_swapped_for_a_link_on_disk_is_not_followed() {
        use std::os::unix::fs::symlink;
        let dir = tempfile::tempdir().unwrap();
        let (kept, secret) = (dir.path().join("kept.txt"), dir.path().join("secret.txt"));
        let alias = dir.path().join("alias.txt");
        std::fs::write(&kept, b"kept").unwrap();
        std::fs::write(&secret, b"secret").unwrap();
        symlink(&kept, &alias).unwrap();
        let files = DroppedFiles::new(Arc::new(LocalDisk::default()));
        let pane = PaneId::new("p1").unwrap();
        files.grant(&pane, &[kept.clone(), alias.clone()]);
        std::fs::remove_file(&kept).unwrap();
        symlink(&secret, &kept).unwrap();
        let swapped = files.read(&pane, &kept, 64);
        std::fs::remove_file(&kept).unwrap();
        std::fs::write(&kept, b"again").unwrap();
        let followed = files.read(&pane, &alias, 64).ok();
        assert!(
            matches!(swapped, Err(Refusal::NotGranted)),
            "swapped: {swapped:?}"
        );
        assert_eq!(
            followed,
            Some(b"again".to_vec()),
            "a dropped link is followed"
        );
    }
}
