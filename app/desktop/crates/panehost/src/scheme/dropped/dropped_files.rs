use std::collections::HashMap;
use std::io::Read;
use std::path::{Component, Path, PathBuf};
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::PaneId;

use crate::scheme::dropped::adapters::local_disk::LocalDisk;
use crate::scheme::dropped::disk::disk_entry::DiskEntry;
use crate::scheme::dropped::disk::drop_disk::DropDisk;
use crate::scheme::dropped::read::follow::Follow;
use crate::scheme::dropped::read::refusal::Refusal;

pub(crate) const MAX_READ_BYTES: u64 = 25 * 1024 * 1024;

type Grants = HashMap<PaneId, HashMap<PathBuf, Follow>>;

#[derive(Debug, Clone)]
pub(crate) struct DroppedFiles {
    grants: Arc<Mutex<Grants>>,
    disk: Arc<dyn DropDisk>,
}

impl Default for DroppedFiles {
    fn default() -> Self {
        Self::new(Arc::new(LocalDisk::default()))
    }
}

impl DroppedFiles {
    pub(crate) fn new(disk: Arc<dyn DropDisk>) -> Self {
        Self {
            grants: Arc::default(),
            disk,
        }
    }

    pub(crate) fn grant(
        &self,
        pane: &PaneId,
        paths: &[PathBuf],
    ) {
        let follows = paths.iter().map(|path| (path.clone(), self.follow(path)));
        let mut grants = self.lock();
        grants.entry(pane.clone()).or_default().extend(follows);
    }

    pub(crate) fn revoke(
        &self,
        pane: &PaneId,
    ) {
        self.lock().remove(pane);
    }

    pub(crate) fn read(
        &self,
        pane: &PaneId,
        path: &Path,
        limit: u64,
    ) -> Result<Vec<u8>, Refusal> {
        let Some(follow) = self.granted(pane, path).filter(|_| is_plain(path)) else {
            return Err(Refusal::NotGranted);
        };
        let (opened, content) = self.disk.open(path)?;
        if follow == Follow::Never && !self.still_at(path, &opened) {
            return Err(Refusal::NotGranted);
        }
        let limit = limit.min(MAX_READ_BYTES);
        if !opened.file {
            return Err(Refusal::NotAFile);
        }
        if opened.len > limit {
            return Err(Refusal::TooLarge);
        }
        let bytes = read_capped(content, limit.saturating_add(1))?;
        if bytes.len() as u64 > limit {
            return Err(Refusal::TooLarge);
        }
        Ok(bytes)
    }

    fn granted(
        &self,
        pane: &PaneId,
        path: &Path,
    ) -> Option<Follow> {
        self.lock().get(pane)?.get(path).copied()
    }

    fn follow(
        &self,
        path: &Path,
    ) -> Follow {
        match self.disk.entry_at(path) {
            Ok(entry) if entry.link => Follow::Link,
            _ => Follow::Never,
        }
    }

    fn still_at(
        &self,
        path: &Path,
        opened: &DiskEntry,
    ) -> bool {
        self.disk
            .entry_at(path)
            .is_ok_and(|now| now.identity == opened.identity)
    }

    fn lock(&self) -> MutexGuard<'_, Grants> {
        self.grants.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

fn read_capped(
    content: Box<dyn Read + Send>,
    cap: u64,
) -> std::io::Result<Vec<u8>> {
    let mut bytes = Vec::new();
    content.take(cap).read_to_end(&mut bytes).map(|_| bytes)
}

fn is_plain(path: &Path) -> bool {
    path.is_absolute()
        && path
            .components()
            .all(|part| !matches!(part, Component::ParentDir | Component::CurDir))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::MemoryDisk;

    fn pane(id: &str) -> PaneId {
        PaneId::new(id).unwrap()
    }

    fn granted(
        disk: &Arc<MemoryDisk>,
        paths: &[PathBuf],
    ) -> DroppedFiles {
        let files = DroppedFiles::new(Arc::<MemoryDisk>::clone(disk));
        files.grant(&pane("p1"), paths);
        files
    }

    fn refusal(read: &Result<Vec<u8>, Refusal>) -> &'static str {
        match read {
            Ok(_) => "read",
            Err(Refusal::NotGranted) => "not granted",
            Err(Refusal::NotAFile) => "not a file",
            Err(Refusal::Unreadable(_)) => "unreadable",
            Err(Refusal::TooLarge) => "too large",
        }
    }

    #[test]
    fn a_dropped_file_is_read_whole_only_by_the_pane_it_was_dropped_on() {
        let disk = Arc::new(MemoryDisk::default());
        let path = disk.file("/drop/pic.png", b"pixels");
        let files = granted(&disk, std::slice::from_ref(&path));
        assert_eq!(
            files.read(&pane("p1"), &path, 6).ok(),
            Some(b"pixels".to_vec()),
            "granted"
        );
        let other = refusal(&files.read(&pane("p2"), &path, 6));
        files.revoke(&pane("p1"));
        let revoked = refusal(&files.read(&pane("p1"), &path, 6));
        assert_eq!(
            (other, revoked),
            ("not granted", "not granted"),
            "another pane, revoked"
        );
    }

    #[test]
    fn only_the_exact_dropped_path_of_a_plain_file_within_the_limit_is_read() {
        let disk = Arc::new(MemoryDisk::default());
        let inner = disk.dir("/drop/inner");
        let kept = disk.file("/drop/inner/kept.txt", b"kept");
        let secret = disk.file("/drop/secret.txt", b"secret");
        let sneaky = disk.file("/drop/inner/../secret.txt", b"secret");
        let huge = disk.file(
            "/drop/huge.bin",
            &vec![0; usize::try_from(MAX_READ_BYTES + 1).unwrap()],
        );
        let missing = PathBuf::from("/drop/gone.txt");
        let relative = disk.file("kept.txt", b"kept");
        let files = granted(
            &disk,
            &[
                kept.clone(),
                inner.clone(),
                sneaky.clone(),
                huge.clone(),
                missing.clone(),
                relative.clone(),
            ],
        );
        let cases = [
            (secret, 100, "not granted", "never dropped"),
            (sneaky, 100, "not granted", "a .. traversal"),
            (inner, 100, "not a file", "a directory"),
            (kept, 3, "too large", "over the caller's limit"),
            (huge, u64::MAX, "too large", "over the host's own maximum"),
            (missing, 100, "unreadable", "gone since the drop"),
            (relative, 100, "not granted", "relative"),
        ];
        for (path, limit, refused, why) in cases {
            assert_eq!(
                refusal(&files.read(&pane("p1"), &path, limit)),
                refused,
                "{why}"
            );
        }
    }

    #[test]
    fn a_dropped_file_swapped_for_a_link_after_the_drop_is_not_followed() {
        let disk = Arc::new(MemoryDisk::default());
        let kept = disk.file("/drop/kept.txt", b"kept");
        disk.file("/drop/secret.txt", b"secret");
        let alias = disk.link("/drop/alias.txt", "/drop/kept.txt");
        let files = granted(&disk, &[kept.clone(), alias.clone()]);
        disk.link("/drop/kept.txt", "/drop/secret.txt");
        let swapped = refusal(&files.read(&pane("p1"), &kept, 64));
        disk.file("/drop/kept.txt", b"again");
        let followed = files.read(&pane("p1"), &alias, 64).ok();
        assert_eq!(
            (swapped, followed),
            ("not granted", Some(b"again".to_vec())),
            "a swapped file is refused, a dropped link is followed"
        );
    }
}
