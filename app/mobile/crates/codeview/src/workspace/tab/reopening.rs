use gpui::Context;
use panehost::{PaneSpec, focus_commands};

use crate::workspace::Workspace;

impl Workspace {
    pub(crate) fn offers_reopening(&self) -> bool {
        self.newest_closed().is_some()
    }

    pub(crate) fn reopen(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(at) = self.newest_closed() else {
            return;
        };
        let spec = self.closed.remove(at);
        let held = self.layout().find_pane(&spec.type_id, &spec.params);
        let held = held.filter(|held| held.state == spec.state);
        if let Some(pane) = held.map(|held| held.pane_id.clone()) {
            return self.apply(focus_commands(self.layout(), &pane), cx);
        }
        self.open(Ok(spec), cx);
    }

    fn newest_closed(&self) -> Option<usize> {
        let thread = &self.thread.as_ref()?.id;
        let of_thread = |spec: &PaneSpec| spec.params.get(layout::THREAD_ID) == Some(thread);
        self.closed.iter().rposition(of_thread)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_closed_tab_comes_back(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.press("close a.rs");
        assert_eq!(screen.tabs(), ["New tab"]);
        screen.press("open reopen-closed");
        assert_eq!(screen.tabs(), ["a.rs"]);
    }
}
