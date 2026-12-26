pub(crate) mod disk;
pub(crate) mod save;

use layout::PaneInstance;

use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::session::persistence::save::save_report::SaveReport;

impl ShellState {
    pub(crate) fn take_notice(&mut self) -> Option<String> {
        self.notice.take()
    }

    pub(crate) fn dropped(&self) -> &[PaneInstance] {
        &self.dropped
    }

    pub(crate) fn save_reports(&self) -> async_channel::Receiver<SaveReport> {
        self.writer.reports()
    }
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::rc::Rc;
    use std::sync::Arc;

    use webview::MockPlatform;

    use super::*;
    use crate::system::test_support::{LAYOUT_PATH, MemoryFiles, mock_host};

    #[test]
    fn a_corrupt_layout_file_starts_fresh_and_leaves_a_notice() {
        let mock = Rc::new(MockPlatform::default());
        let files = Arc::new(MemoryFiles::default());
        files.seed(Path::new(LAYOUT_PATH), "garbage");
        let mut shell = ShellState::new(
            mock_host(&mock),
            files.store(),
            Rc::new(crate::system::test_support::FakeSpace::default()),
        )
        .unwrap();
        assert_eq!(shell.layout().pane_count(), 0, "fresh layout");
        let notice = shell.take_notice().unwrap();
        assert!(notice.contains("layout.json.bad-"), "{notice}");
        assert!(shell.take_notice().is_none(), "shown once");
    }
}
