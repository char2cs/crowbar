use std::path::Path;

use diagnostics::Bundle;

const RUN_DIR: &str = "run/broker";
const NAMES: [&str; 2] = ["engine.crash", "engine.crash.prev"];

pub(super) fn add(
    bundle: &mut Bundle,
    home: Option<&Path>,
) {
    for name in NAMES {
        match home {
            Some(home) => bundle.add_file(name, &home.join(RUN_DIR).join(name)),
            None => bundle.add_missing(name, "the daemon was never started"),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::UNIX_EPOCH;

    use super::*;

    fn holds(
        archive: &[u8],
        name: &str,
    ) -> bool {
        archive
            .windows(name.len())
            .any(|window| window == name.as_bytes())
    }

    #[test]
    #[ignore = "real-infra: writes crash files and a zip in the temp dir"]
    fn the_crash_files_are_taken_from_the_daemons_home_when_they_are_there() {
        let dir = std::env::temp_dir().join(format!("crowbar-crash-{}", std::process::id()));
        std::fs::create_dir_all(dir.join(RUN_DIR)).unwrap();
        let written = |home: Option<&Path>| {
            let mut bundle = Bundle::new("test");
            add(&mut bundle, home);
            std::fs::read(bundle.write(&dir, UNIX_EPOCH).unwrap()).unwrap()
        };
        let without = written(Some(&dir));
        for name in NAMES {
            std::fs::write(dir.join(RUN_DIR).join(name), "panic").unwrap();
        }
        let cases = [
            ("no crash yet", without, false),
            ("after two crashes", written(Some(&dir)), true),
            ("no daemon", written(None), false),
        ];
        for (case, archive, expected) in cases {
            assert_eq!(
                NAMES.map(|name| holds(&archive, name)),
                [expected; 2],
                "{case}"
            );
        }
        std::fs::remove_dir_all(&dir).unwrap();
    }
}
