use std::io;
use std::path::Path;

use crate::shell::ports::file::byte_source::ByteSource;
use crate::shell::shell_state::session::persistence::disk::layout_files::LayoutFiles;

#[derive(Debug, Clone, Copy, Default)]
pub(crate) struct DiskFiles(());

impl LayoutFiles for DiskFiles {
    fn read(
        &self,
        path: &Path,
    ) -> io::Result<String> {
        std::fs::read_to_string(path)
    }

    fn write(
        &self,
        path: &Path,
        bytes: &[u8],
    ) -> io::Result<()> {
        atomicfile::write(path, bytes)
    }

    fn rename(
        &self,
        from: &Path,
        to: &Path,
    ) -> io::Result<()> {
        std::fs::rename(from, to)
    }
}

impl ByteSource for DiskFiles {
    fn read_bytes(
        &self,
        path: &Path,
    ) -> io::Result<Vec<u8>> {
        std::fs::read(path)
    }

    fn is_folder(
        &self,
        path: &Path,
    ) -> bool {
        path.is_dir()
    }

    fn remove_file(
        &self,
        path: &Path,
    ) -> io::Result<()> {
        std::fs::remove_file(path).or_else(gone_already)
    }
}

fn gone_already(error: io::Error) -> io::Result<()> {
    match error.kind() {
        io::ErrorKind::NotFound => Ok(()),
        _ => Err(error),
    }
}

#[cfg(test)]
mod tests {
    use std::io::ErrorKind;

    use super::*;

    const MANIFEST: &str = concat!(env!("CARGO_MANIFEST_DIR"), "/Cargo.toml");

    #[test]
    fn reading_returns_the_text_and_a_missing_file_is_not_found() {
        let files = DiskFiles::default();
        assert!(files.read(Path::new(MANIFEST)).unwrap().contains("crowbar"));
        assert!(
            !files.read_bytes(Path::new(MANIFEST)).unwrap().is_empty(),
            "bytes"
        );
        let missing = files.read(Path::new("/nonexistent-crowbar/layout.json"));
        assert_eq!(missing.unwrap_err().kind(), ErrorKind::NotFound);
        assert!(
            files.is_folder(Path::new(env!("CARGO_MANIFEST_DIR"))),
            "folder"
        );
        assert!(!files.is_folder(Path::new(MANIFEST)), "a file is no folder");
    }

    #[test]
    fn only_removing_what_is_already_gone_is_fine_among_the_failing_changes() {
        let files = DiskFiles::default();
        let beneath_a_file = Path::new(MANIFEST).join("layout.json");
        assert!(files.write(&beneath_a_file, b"{}").is_err(), "write");
        let missing = Path::new("/nonexistent-crowbar/a");
        let renamed = files.rename(missing, Path::new("/nonexistent-crowbar/b"));
        assert_eq!(renamed.unwrap_err().kind(), ErrorKind::NotFound);
        assert!(files.remove_file(missing).is_ok(), "gone already");
        let folder = Path::new(env!("CARGO_MANIFEST_DIR"));
        assert!(files.remove_file(folder).is_err(), "not a file");
    }
}
