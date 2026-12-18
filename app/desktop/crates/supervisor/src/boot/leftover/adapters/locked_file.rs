use std::fs::{File, OpenOptions};
use std::io;
use std::path::Path;

pub(in crate::boot::leftover) type LockedFile = File;

pub(in crate::boot::leftover) fn locked_file(path: &Path) -> io::Result<LockedFile> {
    let file = lock_file(path)?;
    file.try_lock()?;
    Ok(file)
}

pub(in crate::boot::leftover) fn locked_once_free(path: &Path) -> io::Result<LockedFile> {
    let file = lock_file(path)?;
    file.lock()?;
    Ok(file)
}

fn lock_file(path: &Path) -> io::Result<File> {
    if let Some(folder) = path.parent() {
        std::fs::create_dir_all(folder)?;
    }
    let mut options = OpenOptions::new();
    options.create(true).truncate(false).write(true).open(path)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    #[ignore = "real-infra: locks a real file in a temporary home"]
    fn only_one_holder_at_a_time() {
        let home = tempfile::tempdir().unwrap();
        let path = home.path().join("shell").join("backend.lock");
        let first = locked_file(&path);
        assert!(first.is_ok(), "the first instance");
        assert!(locked_file(&path).is_err(), "the second");
    }
}
