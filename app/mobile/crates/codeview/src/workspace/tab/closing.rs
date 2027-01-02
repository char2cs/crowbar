use gpui::Context;
use layout::Command;
use protocol::PaneId;

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::question::inquiry::Inquiry;

impl Workspace {
    pub fn close_shown(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        match self.shown_pane() {
            Some(pane) => self.close(&pane, cx),
            None => self.close_new_tab(cx),
        }
    }

    pub(crate) fn close(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        if self.dirty.contains(pane) {
            return self.ask(Inquiry::Unsaved(pane.clone()), cx);
        }
        self.close_at_once(pane.clone(), cx);
    }

    pub(crate) fn close_at_once(
        &mut self,
        pane: PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.apply(vec![Command::ClosePane { pane }], cx);
    }

    pub(crate) fn close_new_tab(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let last = self.group().and_then(|group| group.tabs().last().cloned());
        if let Some(pane) = last {
            self.select(&pane, cx);
        }
    }

    pub(crate) fn turned_dirty(
        &mut self,
        pane: PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.dirty.mark(pane);
        self.refresh(cx);
        cx.emit(Event::Shown);
    }

    pub(crate) fn turned_clean(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.dirty.clear(pane);
        self.stop_waiting(pane, cx);
        if self.closing.remove(pane) {
            return self.close_at_once(pane.clone(), cx);
        }
        self.refresh(cx);
        cx.emit(Event::Shown);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;
    use crate::workspace::part::event::Event;

    #[gpui::test]
    fn a_tab_with_changes_closes_after_the_answer(cx: &mut TestAppContext) {
        let cases = [
            ("Cancel", vec!["a.rs"], None),
            ("Discard", vec!["New tab"], None),
            ("Save", vec!["New tab"], Some("xsaved")),
        ];
        for (button, tabs, written) in cases {
            let mut screen = Screen::open(cx);
            screen.open_file("a.rs");
            screen.type_into_file("x");
            screen.press("close a.rs");
            screen.answer_alert(button, None);
            assert_eq!(screen.tabs(), tabs, "{button}");
            assert_eq!(screen.written().as_deref(), written, "{button}");
        }
    }

    #[gpui::test]
    fn the_new_tab_goes_when_it_is_closed_and_another_is_there(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.press("new tab");
        screen.come_to_rest();
        assert_eq!(screen.tabs(), ["a.rs", "New tab"]);
        screen.press("close New tab");
        assert_eq!(screen.tabs(), ["a.rs"]);
        assert_eq!(screen.selected().as_deref(), Some("a.rs"));
    }

    #[gpui::test]
    fn what_is_shown_is_unsaved_as_long_as_its_tab_says_so(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        assert!(!screen.is_shown_unsaved());
        let before = screen.count(is_shown);
        screen.type_into_file("x");
        assert!(screen.is_shown_unsaved() && screen.is_marked("a.rs"));
        assert!(screen.count(is_shown) > before, "it is told");
        screen.go_offline();
        screen.save();
        assert!(screen.is_shown_unsaved(), "it waits");
        let before = screen.count(is_shown);
        screen.come_back();
        assert!(!screen.is_shown_unsaved() && !screen.is_marked("a.rs"));
        assert!(screen.count(is_shown) > before, "it is told");
    }

    #[gpui::test]
    fn a_page_is_unsaved_when_it_says_so(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        assert!(!screen.is_shown_unsaved());
        screen.open_file("notes.md");
        let page = screen.shown_page();
        screen.say_ready(&page);
        for dirty in [true, false] {
            let said = format!(r#"{{"sdk":1,"kind":"pane.setDirty","dirty":{dirty}}}"#);
            let before = screen.count(is_shown);
            screen.page_says(&page, &said);
            assert_eq!(screen.is_shown_unsaved(), dirty);
            assert!(screen.count(is_shown) > before, "it is told");
        }
    }

    fn is_shown(event: &Event) -> bool {
        matches!(event, Event::Shown)
    }
}
