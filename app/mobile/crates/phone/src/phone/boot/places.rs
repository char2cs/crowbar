use std::path::{Path, PathBuf};

const STATE_DIR: &str = "Library/Application Support/Crowbar";
const PAGES: &str = "dist-panes";
const SHARED: &str = "shared";

#[must_use]
pub fn state_dir(home: &Path) -> PathBuf {
    home.join(STATE_DIR)
}

#[must_use]
pub fn pages_dir(app: &Path) -> PathBuf {
    app.with_file_name(PAGES)
}

pub(crate) fn shared_dir(temporary: &Path) -> PathBuf {
    temporary.join(SHARED)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn everything_the_app_keeps_has_its_place() {
        let cases = [
            (
                state_dir(Path::new("/data/A1")),
                "/data/A1/Library/Application Support/Crowbar",
            ),
            (
                pages_dir(Path::new("/apps/Crowbar.app/Crowbar")),
                "/apps/Crowbar.app/dist-panes",
            ),
            (shared_dir(Path::new("/tmp")), "/tmp/shared"),
        ];
        for (place, expected) in cases {
            assert_eq!(place, Path::new(expected));
        }
    }
}
