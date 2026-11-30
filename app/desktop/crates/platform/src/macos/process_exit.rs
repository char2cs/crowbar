use std::io;
use std::os::fd::OwnedFd;
use std::time::Duration;

use rustix::buffer::spare_capacity;
use rustix::event::kqueue::{Event, EventFilter, EventFlags, ProcessEvents, kevent, kqueue};
use rustix::process::Pid;

#[derive(Debug)]
pub struct ProcessExit {
    queue: OwnedFd,
}

impl ProcessExit {
    #[expect(unsafe_code, reason = "kevent is unsafe in rustix")]
    pub fn watch(pid: Pid) -> io::Result<Self> {
        let queue = kqueue()?;
        let filter = EventFilter::Proc {
            pid,
            flags: ProcessEvents::EXIT,
        };
        let change = Event::new(filter, EventFlags::ADD, std::ptr::null_mut());
        let none: &mut [Event] = &mut [];
        // SAFETY: a process filter names a pid, so no descriptor has to outlive the queue.
        unsafe { kevent(&queue, &[change], none, None) }?;
        Ok(Self { queue })
    }

    #[expect(unsafe_code, reason = "kevent is unsafe in rustix")]
    pub fn within(
        &self,
        limit: Duration,
    ) -> io::Result<bool> {
        let mut seen: Vec<Event> = Vec::with_capacity(1);
        // SAFETY: nothing is registered here, so no descriptor has to outlive the queue.
        let events = unsafe { kevent(&self.queue, &[], spare_capacity(&mut seen), Some(limit)) }?;
        Ok(events > 0)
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
