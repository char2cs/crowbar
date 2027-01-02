use std::path::{Path, PathBuf};
use std::process::Command;

use crate::daemon::Daemon;

type Built<T> = Result<T, Box<dyn std::error::Error>>;

const SEED: &str = include_str!("long_chat.py");
const LEDGER: &str = "agents.db";

pub(crate) struct LongChat {
    pub(crate) id: &'static str,
    pub(crate) calls: usize,
    pub(crate) letters: usize,
}

impl LongChat {
    pub(crate) fn write(
        &self,
        daemon: &Daemon,
    ) -> Built<u64> {
        let ledger = found(daemon.home(), LEDGER)?.ok_or("the daemon keeps no ledger")?;
        let written = Command::new("python3")
            .args(["-c", SEED])
            .arg(ledger)
            .arg(self.id)
            .args([self.calls, self.letters].map(|size| size.to_string()))
            .output()?;
        if !written.status.success() {
            return Err(String::from_utf8_lossy(&written.stderr).into());
        }
        Ok(String::from_utf8(written.stdout)?.trim().parse()?)
    }
}

fn found(
    folder: &Path,
    name: &str,
) -> std::io::Result<Option<PathBuf>> {
    for entry in std::fs::read_dir(folder)? {
        let path = entry?.path();
        if path.ends_with(name) {
            return Ok(Some(path));
        }
        let deeper = if path.is_dir() {
            found(&path, name)?
        } else {
            None
        };
        if deeper.is_some() {
            return Ok(deeper);
        }
    }
    Ok(None)
}
