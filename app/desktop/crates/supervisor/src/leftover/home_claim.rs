use std::path::{Path, PathBuf};

use crate::journal_sink::emit;
use crate::leftover::adapters::{LockedFile, locked_file};
use crate::leftover::leftover_event::LeftoverEvent;

#[derive(Debug)]
pub(crate) struct HomeClaim {
    path: PathBuf,
    lock: Option<LockedFile>,
}

impl HomeClaim {
    pub(crate) fn at(path: &Path) -> Self {
        Self {
            path: path.to_path_buf(),
            lock: None,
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
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_home_that_cannot_be_locked_is_not_claimed() {
        assert!(!HomeClaim::at(Path::new("/dev/null/backend.lock")).hold());
    }
}
