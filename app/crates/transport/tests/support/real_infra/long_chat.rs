use std::process::Command;

use crate::daemon::Daemon;

type Built<T> = Result<T, Box<dyn std::error::Error>>;

const SEED: &str = include_str!("long_chat.py");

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
        let written = Command::new("python3")
            .args(["-c", SEED])
            .arg(daemon.home())
            .arg(self.id)
            .args([self.calls, self.letters].map(|size| size.to_string()))
            .output()?;
        if !written.status.success() {
            return Err(String::from_utf8_lossy(&written.stderr).into());
        }
        Ok(String::from_utf8(written.stdout)?.trim().parse()?)
    }
}
