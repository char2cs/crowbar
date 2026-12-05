use std::collections::HashMap;
use std::fs::{File, Metadata};
use std::io::Read;
use std::path::{Component, Path, PathBuf};
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::PaneId;

pub(crate) const MAX_READ_BYTES: u64 = 25 * 1024 * 1024;

type Grants = HashMap<PaneId, HashMap<PathBuf, Follow>>;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
enum Follow {
    Link,
    Never,
}

#[derive(Debug, Clone, Default)]
pub(crate) struct DroppedFiles {
    grants: Arc<Mutex<Grants>>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Refusal {
    NotGranted,
    NotAFile,
    Unreadable,
    TooLarge,
}

impl DroppedFiles {
    pub(crate) fn grant(
        &self,
        pane: &PaneId,
        paths: &[PathBuf],
    ) {
        let follows = paths.iter().map(|path| (path.clone(), follow(path)));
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
        let file = File::open(path).map_err(|_| Refusal::Unreadable)?;
        let meta = file.metadata().map_err(|_| Refusal::Unreadable)?;
        if follow == Follow::Never && !still_at(path, &meta) {
            return Err(Refusal::NotGranted);
        }
        let limit = limit.min(MAX_READ_BYTES);
        if !meta.is_file() {
            return Err(Refusal::NotAFile);
        }
        if meta.len() > limit {
            return Err(Refusal::TooLarge);
        }
        let mut bytes = Vec::new();
        file.take(limit.saturating_add(1))
            .read_to_end(&mut bytes)
            .map_err(|_| Refusal::Unreadable)?;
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

    fn lock(&self) -> MutexGuard<'_, Grants> {
        self.grants.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

fn follow(path: &Path) -> Follow {
    let link = std::fs::symlink_metadata(path).is_ok_and(|meta| meta.is_symlink());
    if link { Follow::Link } else { Follow::Never }
}

// The opened file must still be what sits at the path, so a dropped file
// swapped for a link after the drop is never followed to another file.
#[cfg(unix)]
fn still_at(
    path: &Path,
    opened: &Metadata,
) -> bool {
    use std::os::unix::fs::MetadataExt;
    std::fs::symlink_metadata(path)
        .is_ok_and(|now| (now.dev(), now.ino()) == (opened.dev(), opened.ino()))
}

#[cfg(not(unix))]
fn still_at(
    _: &Path,
    _: &Metadata,
) -> bool {
    true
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

    fn pane(id: &str) -> PaneId {
        PaneId::new(id).unwrap()
    }

    fn granted(paths: &[&Path]) -> DroppedFiles {
        let files = DroppedFiles::default();
        let paths: Vec<PathBuf> = paths.iter().map(|path| path.to_path_buf()).collect();
        files.grant(&pane("p1"), &paths);
        files
    }

    #[test]
    fn a_dropped_file_is_read_whole_only_by_the_pane_it_was_dropped_on() {
        let dir = tempfile::tempdir().unwrap();
        let path = dir.path().join("pic.png");
        std::fs::write(&path, b"pixels").unwrap();
        let files = granted(&[&path]);
        assert_eq!(
            files.read(&pane("p1"), &path, 6),
            Ok(b"pixels".to_vec()),
            "granted"
        );
        assert_eq!(
            files.read(&pane("p2"), &path, 6),
            Err(Refusal::NotGranted),
            "another pane"
        );
        files.revoke(&pane("p1"));
        assert_eq!(
            files.read(&pane("p1"), &path, 6),
            Err(Refusal::NotGranted),
            "revoked"
        );
    }

    #[test]
    fn only_the_exact_dropped_path_of_a_plain_file_within_the_limit_is_read() {
        let dir = tempfile::tempdir().unwrap();
        let inner = dir.path().join("inner");
        std::fs::create_dir(&inner).unwrap();
        let (kept, secret) = (inner.join("kept.txt"), dir.path().join("secret.txt"));
        std::fs::write(&kept, b"kept").unwrap();
        std::fs::write(&secret, b"secret").unwrap();
        let sneaky = inner.join("..").join("secret.txt");
        let files = granted(&[&kept, &inner, &sneaky]);
        let cases = [
            (secret.clone(), 100, Refusal::NotGranted, "never dropped"),
            (sneaky, 100, Refusal::NotGranted, "a .. traversal"),
            (inner, 100, Refusal::NotAFile, "a directory"),
            (kept, 3, Refusal::TooLarge, "over the caller's limit"),
            (
                PathBuf::from("kept.txt"),
                100,
                Refusal::NotGranted,
                "relative",
            ),
        ];
        for (path, limit, refusal, why) in cases {
            assert_eq!(files.read(&pane("p1"), &path, limit), Err(refusal), "{why}");
        }
    }

    #[test]
    fn no_caller_limit_lets_the_host_read_more_than_its_own_maximum() {
        let dir = tempfile::tempdir().unwrap();
        let path = dir.path().join("huge.bin");
        let file = File::create(&path).unwrap();
        file.set_len(MAX_READ_BYTES + 1).unwrap();
        let files = granted(&[&path]);
        assert_eq!(
            files.read(&pane("p1"), &path, u64::MAX),
            Err(Refusal::TooLarge)
        );
    }

    #[cfg(unix)]
    #[test]
    fn a_dropped_file_swapped_for_a_link_after_the_drop_is_not_followed() {
        use std::os::unix::fs::symlink;
        let dir = tempfile::tempdir().unwrap();
        let (kept, secret) = (dir.path().join("kept.txt"), dir.path().join("secret.txt"));
        let alias = dir.path().join("alias.txt");
        std::fs::write(&kept, b"kept").unwrap();
        std::fs::write(&secret, b"secret").unwrap();
        symlink(&kept, &alias).unwrap();
        let files = granted(&[&kept, &alias]);
        std::fs::remove_file(&kept).unwrap();
        symlink(&secret, &kept).unwrap();
        assert_eq!(
            files.read(&pane("p1"), &kept, 64),
            Err(Refusal::NotGranted),
            "swapped"
        );
        std::fs::remove_file(&kept).unwrap();
        std::fs::write(&kept, b"again").unwrap();
        assert_eq!(
            files.read(&pane("p1"), &alias, 64),
            Ok(b"again".to_vec()),
            "a dropped link is followed"
        );
    }
}
