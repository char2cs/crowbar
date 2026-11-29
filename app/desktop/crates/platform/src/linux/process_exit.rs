use std::io;
use std::os::fd::OwnedFd;
use std::time::Duration;

use rustix::event::{PollFd, PollFlags, Timespec, poll};
use rustix::process::{Pid, PidfdFlags, pidfd_open};

#[derive(Debug)]
pub struct ProcessExit {
    process: OwnedFd,
}

impl ProcessExit {
    pub fn watch(pid: Pid) -> io::Result<Self> {
        let process = pidfd_open(pid, PidfdFlags::empty())?;
        Ok(Self { process })
    }

    pub fn within(
        &self,
        limit: Duration,
    ) -> io::Result<bool> {
        let limit = Timespec::try_from(limit).map_err(io::Error::other)?;
        let mut watched = [PollFd::new(&self.process, PollFlags::IN)];
        let ready = rustix::io::retry_on_intr(|| poll(&mut watched, Some(&limit)))?;
        Ok(ready > 0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    #[ignore = "real-infra: watches a real child process exit"]
    fn an_exit_is_reported_only_once_the_process_is_gone() {
        let mut child = std::process::Command::new("sleep")
            .arg("60")
            .spawn()
            .unwrap();
        let exit = ProcessExit::watch(Pid::from_child(&child)).unwrap();
        assert!(!exit.within(Duration::ZERO).unwrap(), "still running");
        child.kill().unwrap();
        assert!(exit.within(Duration::from_secs(30)).unwrap(), "gone");
        child.wait().unwrap();
    }
}
