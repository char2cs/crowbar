use std::sync::{Arc, Mutex, PoisonError, RwLock, RwLockReadGuard};

use crate::error::Error;
use crate::host::hosts::store::document::Document;
use crate::host::hosts::store::roster::Roster;
use crate::host::hosts::store::storage::Storage;

#[derive(Debug, Default)]
pub(crate) struct Ledger {
    roster: RwLock<Roster>,
    writer: Mutex<()>,
    storage: Option<Arc<dyn Storage>>,
}

impl Ledger {
    pub(crate) fn open(storage: Arc<dyn Storage>) -> Result<Self, Error> {
        let roster = Document::load(storage.as_ref())?;
        Ok(Self {
            roster: RwLock::new(roster),
            writer: Mutex::new(()),
            storage: Some(storage),
        })
    }

    pub(crate) fn read(&self) -> RwLockReadGuard<'_, Roster> {
        self.roster.read().unwrap_or_else(PoisonError::into_inner)
    }

    pub(crate) fn change(
        &self,
        edit: impl FnOnce(&mut Roster),
    ) -> Result<(), Error> {
        let _writer = self.writer.lock().unwrap_or_else(PoisonError::into_inner);
        let mut next = self.read().clone();
        edit(&mut next);
        if let Some(storage) = &self.storage {
            Document::save(storage.as_ref(), &next)?;
        }
        *self.roster.write().unwrap_or_else(PoisonError::into_inner) = next;
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::hosts::test_support::MemoryStorage;

    #[test]
    fn readers_are_not_blocked_while_a_write_is_on_disk() {
        let ledger = Ledger::open(MemoryStorage::shared()).unwrap();
        let writing = ledger.writer.lock().unwrap();
        assert_eq!(
            ledger.read().hosts.len(),
            0,
            "reads need only the read lock"
        );
        drop(writing);
    }
}
