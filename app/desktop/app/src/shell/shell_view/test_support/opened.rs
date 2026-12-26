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
    pub(crate) preferences: Arc<crate::system::test_support::MemoryPreferences>,
    pub(crate) space: Rc<crate::system::test_support::FakeSpace>,
    pub(crate) quits: Rc<std::cell::Cell<usize>>,
    pub(crate) drafts: crate::system::test_support::MemoryDraftFile,
    pub(crate) streams: tokio::runtime::Runtime,
    pub(crate) app_time_ahead: Rc<std::cell::Cell<std::time::Duration>>,
}
