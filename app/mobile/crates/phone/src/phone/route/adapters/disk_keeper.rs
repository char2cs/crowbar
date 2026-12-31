use std::io;
use std::path::PathBuf;

use crate::phone::route::keeping::keeper::Keeper;
use crate::phone::route::keeping::kept::Kept;

const PLACE_FILE: &str = "route.json";
const TABS_FILE: &str = "tabs.json";

#[derive(Debug)]
pub struct DiskKeeper {
    pub directory: PathBuf,
}

impl DiskKeeper {
    fn path(
        &self,
        kept: Kept,
    ) -> PathBuf {
        self.directory.join(match kept {
            Kept::Place => PLACE_FILE,
            Kept::Tabs => TABS_FILE,
        })
    }
}

impl Keeper for DiskKeeper {
    fn read(
        &self,
        kept: Kept,
    ) -> io::Result<Option<String>> {
        match std::fs::read_to_string(self.path(kept)) {
            Ok(text) => Ok(Some(text)),
            Err(error) if error.kind() == io::ErrorKind::NotFound => Ok(None),
            Err(error) => Err(error),
        }
    }

    fn write(
        &self,
        kept: Kept,
        text: &str,
    ) -> io::Result<()> {
        atomicfile::write(&self.path(kept), text.as_bytes())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_missing_file_is_no_place_and_an_unwritable_one_is_an_error() {
        let keeper = |directory: &str| DiskKeeper {
            directory: PathBuf::from(directory),
        };
        for kept in [Kept::Place, Kept::Tabs] {
            assert!(keeper("/dev/null").write(kept, "{}").is_err(), "{kept:?}");
            let read = keeper("/nonexistent-crowbar-home").read(kept);
            assert!(matches!(read, Ok(None)), "{kept:?}");
        }
    }
}
