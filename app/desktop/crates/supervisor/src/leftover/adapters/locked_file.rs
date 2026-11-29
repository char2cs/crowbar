use std::fs::{File, OpenOptions};
use std::io;
use std::path::Path;

pub(in crate::leftover) type LockedFile = File;

pub(in crate::leftover) fn locked_file(path: &Path) -> io::Result<LockedFile> {
    if let Some(folder) = path.parent() {
        std::fs::create_dir_all(folder)?;
    }
    let mut options = OpenOptions::new();
    let file = options
        .create(true)
        .truncate(false)
        .write(true)
        .open(path)?;
    file.try_lock()?;
    Ok(file)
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
