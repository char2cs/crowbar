use std::path::PathBuf;

use crate::daemon::daemon_link::DaemonLink;

impl DaemonLink {
    pub(in crate::daemon) fn socket(&self) -> Option<PathBuf> {
        self.state.socket()
    }

    pub(in crate::daemon) fn log(&self) -> Option<PathBuf> {
        self.state.log()
    }

    pub(in crate::daemon) fn home(&self) -> Option<PathBuf> {
        self.state.home()
    }
}

#[cfg(test)]
mod tests {
    use crate::system::test_support::link_without_daemon;

    #[test]
    fn a_link_that_launched_nothing_has_no_paths() {
        let link = link_without_daemon();
        assert_eq!((link.socket(), link.log(), link.home()), (None, None, None));
    }
}
