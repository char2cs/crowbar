use std::io;
use std::path::PathBuf;

use crate::phone::route::keeper::Keeper;

#[derive(Debug)]
pub struct DiskKeeper {
    pub path: PathBuf,
}

impl Keeper for DiskKeeper {
    fn read(&self) -> io::Result<Option<String>> {
        match std::fs::read_to_string(&self.path) {
            Ok(text) => Ok(Some(text)),
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(None),
            Err(error) => Err(error),
        }
    }

    fn write(
        &self,
        text: &str,
    ) -> io::Result<()> {
        atomicfile::write(&self.path, text.as_bytes())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_missing_file_is_no_place_and_an_unwritable_one_is_an_error() {
        let path = PathBuf::from("/dev/null/route.json");
        let keeper = DiskKeeper { path };
        assert!(keeper.write("{}").is_err());
        let path = PathBuf::from("/nonexistent-crowbar-home/route.json");
        assert!(matches!(DiskKeeper { path }.read(), Ok(None)));
    }
}
