use std::path::{Path, PathBuf};

const STATE_DIR: &str = "Library/Application Support/Crowbar";
const PAGES: &str = "dist-panes";

#[must_use]
pub fn state_dir(home: &Path) -> PathBuf {
    home.join(STATE_DIR)
}

#[must_use]
pub fn pages_dir(app: &Path) -> PathBuf {
    app.with_file_name(PAGES)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_app_keeps_its_state_in_its_home() {
        assert_eq!(
            state_dir(Path::new("/data/A1")),
            Path::new("/data/A1/Library/Application Support/Crowbar")
        );
    }

    #[test]
    fn the_pages_lie_beside_the_program_in_the_app() {
        assert_eq!(
            pages_dir(Path::new("/apps/Crowbar.app/Crowbar")),
            Path::new("/apps/Crowbar.app/dist-panes")
        );
    }
}
