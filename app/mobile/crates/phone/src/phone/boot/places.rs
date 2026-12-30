use std::path::{Path, PathBuf};

const STATE_DIR: &str = "Library/Application Support/Crowbar";

#[must_use]
pub fn state_dir(home: &Path) -> PathBuf {
    home.join(STATE_DIR)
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
}
