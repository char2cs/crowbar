use std::path::Path;

use crate::journal_sink::emit;
use crate::leftover::adapters::{LockedFile, locked_file};
use crate::leftover::leftover_event::LeftoverEvent;

#[derive(Debug)]
pub(crate) struct HomeClaim {
    _lock: LockedFile,
}

impl HomeClaim {
    pub(crate) fn take(path: &Path) -> Option<Self> {
        locked_file(path)
            .inspect_err(|error| emit(&LeftoverEvent::Unclaimed { error }))
            .ok()
            .map(|lock| Self { _lock: lock })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_home_that_cannot_be_locked_is_not_claimed() {
        assert!(HomeClaim::take(Path::new("/dev/null/backend.lock")).is_none());
    }
}
