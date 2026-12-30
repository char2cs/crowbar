use std::path::Path;

use crate::error::Error;
use crate::platform::desktop::Desktop;
use crate::platform::launch::Launch;

pub fn open_path(path: &Path) -> Result<(), Error> {
    let resolved = resolve(path)?;
    Launch::open(Desktop::current(), resolved).spawn()
}

pub fn reveal_in_file_manager(path: &Path) -> Result<(), Error> {
    let resolved = resolve(path)?;
    if resolved.is_dir() {
        return Launch::reveal_directory(Desktop::current(), &resolved).spawn();
    }
    Launch::reveal(Desktop::current(), &resolved).spawn()
}

fn resolve(path: &Path) -> Result<std::path::PathBuf, Error> {
    path.canonicalize().map_err(|source| Error::Unresolved {
        path: path.to_path_buf(),
        source,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_missing_path_is_reported_before_any_launcher_runs() {
        let missing = Path::new("/definitely/not/here/crowbar");
        assert!(matches!(
            reveal_in_file_manager(missing),
            Err(Error::Unresolved { .. })
        ));
        assert!(matches!(open_path(missing), Err(Error::Unresolved { .. })));
    }
}
