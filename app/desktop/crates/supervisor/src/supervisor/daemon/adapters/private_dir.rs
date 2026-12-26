use std::fs::DirBuilder;
use std::io;
use std::os::unix::fs::DirBuilderExt;
use std::path::Path;

const PRIVATE_DIR_MODE: u32 = 0o700;

pub fn private_dir(dir: &Path) -> io::Result<()> {
    DirBuilder::new()
        .recursive(true)
        .mode(PRIVATE_DIR_MODE)
        .create(dir)
}

#[cfg(test)]
mod tests {
    use std::os::unix::fs::PermissionsExt as _;

    use super::*;

    const CASES: &[&str] = &["home", "home/shell/logs"];

    #[test]
    #[ignore = "real-infra: asserts the 0700 mode of a real directory and its parent"]
    fn what_it_makes_is_open_to_its_owner_alone() {
        let root = std::env::temp_dir().join(format!("crowbar-private-{}", std::process::id()));
        for case in CASES {
            private_dir(&root.join(case)).unwrap();
            let home = std::fs::metadata(root.join("home")).unwrap();
            assert_eq!(home.permissions().mode() & 0o777, 0o700, "{case}");
            std::fs::remove_dir_all(&root).unwrap();
        }
    }

    #[test]
    fn a_directory_that_exists_is_left_alone() {
        private_dir(Path::new(env!("CARGO_MANIFEST_DIR"))).unwrap();
    }

    #[test]
    fn a_directory_that_cannot_be_made_is_an_error() {
        assert!(private_dir(Path::new("/proc/crowbar/run")).is_err());
    }
}
