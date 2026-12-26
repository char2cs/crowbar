use std::io;
use std::path::{Path, PathBuf};
use std::sync::{Arc, Mutex, PoisonError};

use crate::host::hosts::store::storage::Storage;

#[derive(Debug, Default)]
pub(crate) struct MemoryStorage {
    path: PathBuf,
    bytes: Mutex<Option<Vec<u8>>>,
    failing: Mutex<bool>,
}

impl MemoryStorage {
    pub(crate) fn shared() -> Arc<Self> {
        Arc::new(Self {
            path: PathBuf::from("hosts.json"),
            ..Self::default()
        })
    }

    pub(crate) fn fail_writes(&self) {
        *self.failing.lock().unwrap_or_else(PoisonError::into_inner) = true;
    }
}

impl Storage for MemoryStorage {
    fn location(&self) -> &Path {
        &self.path
    }

    fn load(&self) -> io::Result<Option<Vec<u8>>> {
        Ok(self
            .bytes
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .clone())
    }

    fn store(
        &self,
        bytes: &[u8],
    ) -> io::Result<()> {
        if *self.failing.lock().unwrap_or_else(PoisonError::into_inner) {
            return Err(io::Error::other("the disk refused the write"));
        }
        *self.bytes.lock().unwrap_or_else(PoisonError::into_inner) = Some(bytes.to_vec());
        Ok(())
    }
}
