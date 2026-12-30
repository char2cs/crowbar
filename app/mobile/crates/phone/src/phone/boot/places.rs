use std::path::{Path, PathBuf};

const STATE_DIR: &str = "Library/Application Support/Crowbar";
const PAGES_DIR: &str = "dist";

#[must_use]
pub fn state_dir(home: &Path) -> PathBuf {
    home.join(STATE_DIR)
}

#[must_use]
pub fn pages_dir(executable: &Path) -> PathBuf {
    executable.with_file_name(PAGES_DIR)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_app_keeps_its_state_in_its_home_and_finds_its_pages_in_its_bundle() {
        type Case = (fn(&Path) -> PathBuf, &'static str, &'static str);
        const CASES: [Case; 2] = [
            (
                state_dir,
                "/data/A1",
                "/data/A1/Library/Application Support/Crowbar",
            ),
            (
                pages_dir,
                "/apps/Crowbar.app/Crowbar",
                "/apps/Crowbar.app/dist",
            ),
        ];
        for (place, from, want) in CASES {
            assert_eq!(place(Path::new(from)), Path::new(want));
        }
    }
}
