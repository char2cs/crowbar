use gpui::Entity;
use protocol::PaneId;
use std::rc::Rc;
use std::sync::Arc;

use crate::shell::shell_view::ShellView;

pub(crate) struct Opened {
    pub(crate) shell: Entity<ShellView>,
    pub(crate) window: gpui::VisualTestContext,
    pub(crate) mock: Rc<webview::MockPlatform>,
    pub(crate) pane: PaneId,
    pub(in crate::shell::shell_view) preferences:
        Arc<crate::system::test_support::MemoryPreferences>,
    pub(in crate::shell::shell_view) space: Rc<crate::system::test_support::FakeSpace>,
    pub(in crate::shell::shell_view) quits: Rc<std::cell::Cell<usize>>,
    pub(in crate::shell::shell_view) drafts: crate::system::test_support::MemoryDraftFile,
    pub(in crate::shell::shell_view) streams: tokio::runtime::Runtime,
}
