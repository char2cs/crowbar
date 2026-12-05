use std::collections::{HashMap, HashSet};
use std::fs::File;
use std::io::Read;
use std::path::{Component, Path, PathBuf};
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::PaneId;

type Grants = HashMap<PaneId, HashSet<PathBuf>>;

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
        paths: &[String],
    ) {
        let mut grants = self.lock();
        let granted = grants.entry(pane.clone()).or_default();
        granted.extend(paths.iter().map(PathBuf::from));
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
        if !is_plain(path) || !self.is_granted(pane, path) {
            return Err(Refusal::NotGranted);
        }
        let file = File::open(path).map_err(|_| Refusal::Unreadable)?;
        let meta = file.metadata().map_err(|_| Refusal::Unreadable)?;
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

    fn is_granted(
        &self,
        pane: &PaneId,
        path: &Path,
    ) -> bool {
        self.lock()
            .get(pane)
            .is_some_and(|granted| granted.contains(path))
    }

    fn lock(&self) -> MutexGuard<'_, Grants> {
        self.grants.lock().unwrap_or_else(PoisonError::into_inner)
    }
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
        let names: Vec<String> = paths.iter().map(|p| p.display().to_string()).collect();
        files.grant(&pane("p1"), &names);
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
}
