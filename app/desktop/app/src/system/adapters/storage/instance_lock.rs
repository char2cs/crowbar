use std::fs::{File, OpenOptions, TryLockError};
use std::io;
use std::path::Path;

const NAME: &str = "app.lock";

#[derive(Debug)]
pub(crate) struct InstanceLock {
    _held: File,
}

impl InstanceLock {
    pub(crate) fn take(state_dir: &Path) -> io::Result<Option<Self>> {
        let mut options = OpenOptions::new();
        let options = options.create(true).truncate(false).write(true);
        let file = options.open(state_dir.join(NAME))?;
        match file.try_lock() {
            Ok(()) => Ok(Some(Self { _held: file })),
            Err(TryLockError::WouldBlock) => Ok(None),
            Err(TryLockError::Error(error)) => Err(error),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    #[ignore = "real-infra: locks a real file in a temporary home"]
    fn a_home_has_one_holder_until_it_lets_go() {
        let home = std::env::temp_dir().join(format!("crowbar-instance-{}", std::process::id()));
        std::fs::create_dir_all(&home).unwrap();
        let first = InstanceLock::take(&home).unwrap();
        assert!(first.is_some());
        assert!(InstanceLock::take(&home).unwrap().is_none(), "the second");
        drop(first);
        assert!(InstanceLock::take(&home).unwrap().is_some(), "free again");
        std::fs::remove_dir_all(&home).unwrap();
    }
}
