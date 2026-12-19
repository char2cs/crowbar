use gpui::App;
use layout::ScrollFacts;
use protocol::PaneId;

use crate::panes::surface::content::source::native_panes::NativePanes;

impl NativePanes {
    pub(crate) fn scroll_facts(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> ScrollFacts {
        if let Some(facts) = self.terminals.scroll_facts(pane, cx) {
            return facts;
        }
        if self.editors.draws(pane) {
            return self.editors.scroll_facts(pane, cx);
        }
        ScrollFacts::KEEPS
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
    use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;

    #[gpui::test]
    fn a_native_pane_that_scrolls_neither_as_terminal_nor_editor_keeps_its_swipes(
        cx: &mut TestAppContext
    ) {
        let native = NativePanes::new(
            crate::system::test_support::idle_terminals(TerminalIds::default()),
            IdeMenuPanes::new(async_channel::unbounded().0),
            crate::system::test_support::idle_editors(),
            crate::system::test_support::idle_settings(),
        );
        let pane = PaneId::new("settings").unwrap();
        let facts = cx.update(|cx| native.scroll_facts(&pane, cx));
        assert_eq!(facts, ScrollFacts::KEEPS);
    }
}
