use layout::PaneInstance;

use crate::panes::strip::ide::tab::tab_looks;
use crate::panes::surface::content::source::shell_pane_source::{ChatLocks, ShellPaneSource};

impl ShellPaneSource {
    pub(crate) fn locking(
        mut self,
        locks: ChatLocks,
    ) -> Self {
        self.locks = locks;
        self
    }

    pub(super) fn locked(
        &self,
        instance: &PaneInstance,
    ) -> Option<String> {
        tab_looks::file_chat_of(instance).and_then(|chat| (self.locks)(chat))
    }
}

#[cfg(test)]
mod tests {
    use ideshell::{TabAccess, TabLooks as _};
    use panehost::PaneKinds as _;
    use protocol::PaneId;

    use super::*;
    use crate::panes::strip::tracking::dirty::titles::Titles;
    use crate::panes::surface::browser::browser_bars::BrowserBars;
    use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
    use crate::panes::surface::content::source::native_panes::NativePanes;
    use crate::panes::surface::kinds::core::serials::Serials;
    use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;
    use crate::system::test_support::idle_terminals;

    const REASON: &str = "Read-only: this branch is locked";

    fn pane(
        kind: &str,
        thread: &str,
    ) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new("p1").unwrap(),
            type_id: protocol::PaneTypeId::new(kind).unwrap(),
            params: protocol::Params::default()
                .with("threadId", thread)
                .unwrap(),
            state: protocol::PaneState::default(),
        }
    }

    fn source() -> ShellPaneSource {
        ShellPaneSource::new(
            Titles::default(),
            Serials::above(&layout::Layout::default()),
            BrowserBars::new(
                crate::panes::surface::browser::browser_ids::BrowserIds::default(),
                async_channel::unbounded().0,
            ),
            NativePanes::new(
                idle_terminals(TerminalIds::default()),
                IdeMenuPanes::new(async_channel::unbounded().0),
                crate::system::test_support::idle_editors(),
                crate::system::test_support::idle_settings(),
            ),
        )
        .locking(std::rc::Rc::new(|chat| {
            (chat == "locked").then(|| REASON.to_owned())
        }))
    }

    #[test]
    fn only_a_file_of_a_locked_chat_is_read_only() {
        let source = source();
        let cases = [
            (
                "a file of the locked chat",
                "core.editor",
                "locked",
                TabAccess::ReadOnly(REASON.into()),
            ),
            (
                "a file of another chat",
                "core.editor",
                "open",
                TabAccess::Writable,
            ),
            (
                "a terminal of the locked chat",
                "core.terminal",
                "locked",
                TabAccess::Writable,
            ),
        ];
        for (name, kind, chat, expected) in cases {
            assert_eq!(
                source.tab_look(&pane(kind, chat)).access,
                expected,
                "{name}"
            );
        }
    }

    #[test]
    fn the_page_of_a_locked_file_is_given_the_reason() {
        let source = source();
        let locked = source.read_only_reason(&pane("core.editor", "locked"));
        let open = source.read_only_reason(&pane("core.editor", "open"));
        assert_eq!(locked.as_deref(), Some(REASON));
        assert_eq!(open, None);
    }
}
