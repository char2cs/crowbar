use std::io;
use std::path::{Path, PathBuf};

use tokio::sync::oneshot;

use crate::boot::leftover::leftover_event::LeftoverEvent;
use crate::fault::journal_sink::emit;
use crate::supervisor::daemon::adapters::locked_file::{LockedFile, locked_file, locked_once_free};

#[derive(Debug)]
pub(crate) struct HomeClaim {
    path: PathBuf,
    lock: Option<LockedFile>,
    waiting: Option<oneshot::Receiver<io::Result<LockedFile>>>,
}

impl HomeClaim {
    pub(crate) fn at(path: &Path) -> Self {
        Self {
            path: path.to_path_buf(),
            lock: None,
            waiting: None,
        }
    }

    pub(crate) fn hold(&mut self) -> bool {
        if self.lock.is_none() {
            match locked_file(&self.path) {
                Ok(lock) => self.lock = Some(lock),
                Err(error) => emit(&LeftoverEvent::Unclaimed { error: &error }),
            }
        }
        self.lock.is_some()
    }

    pub(crate) fn newly_held(&mut self) -> bool {
        self.lock.is_none() && self.hold()
    }

    pub(crate) async fn until_inherited(&mut self) {
        if self.lock.is_some() {
            return std::future::pending().await;
        }
        let path = &self.path;
        let waiting = self.waiting.get_or_insert_with(|| waiter(path.clone()));
        let answered = waiting.await;
        self.waiting = None;
        let Ok(Ok(lock)) = answered else {
            return std::future::pending().await;
        };
        self.lock = Some(lock);
    }
}

fn waiter(path: PathBuf) -> oneshot::Receiver<io::Result<LockedFile>> {
    let (freed, waiting) = oneshot::channel();
    std::thread::spawn(move || answer(&path, freed));
    waiting
}

fn answer(
    path: &Path,
    freed: oneshot::Sender<io::Result<LockedFile>>,
) {
    let locked =
        locked_once_free(path).inspect_err(|error| emit(&LeftoverEvent::Unclaimed { error }));
    if freed.send(locked).is_err() {
        tracing::debug!("nothing waits for this home any more");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    async fn let_go(claim: HomeClaim) {
        tokio::task::yield_now().await;
        drop(claim);
    }

    #[tokio::test]
    #[ignore = "real-infra: locks a real file in a temporary home"]
    async fn a_claim_inherits_the_home_once_its_holder_lets_go() {
        let home = tempfile::tempdir().unwrap();
        let path = home.path().join("backend.lock");
        let mut first = HomeClaim::at(&path);
        let mut second = HomeClaim::at(&path);
        assert!(first.newly_held() && !second.hold());
        tokio::join!(second.until_inherited(), let_go(first));
        assert!(!second.newly_held() && second.hold());
    }

    #[test]
    fn a_home_that_cannot_be_locked_is_not_claimed() {
        assert!(!HomeClaim::at(Path::new("/dev/null/backend.lock")).hold());
    }
}
