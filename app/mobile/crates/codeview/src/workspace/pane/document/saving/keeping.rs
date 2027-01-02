use gpui::Context;
use panehost::chat_of_pane;
use protocol::PaneId;

use crate::workspace::Workspace;
use crate::workspace::pane::document::saving::standing::Standing;

impl Workspace {
    pub(crate) fn show_kept_words(&self) {
        let panes = self.layout().pane_ids();
        for pane in panes.filter(|pane| self.is_out_of_reach(pane)) {
            self.editors.show_kept_draft(&pane);
        }
    }

    pub(crate) fn is_out_of_reach(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.editors.is_unread(pane) && !self.reaches(pane)
    }

    pub(crate) fn cannot_load(
        &self,
        pane: &PaneId,
    ) -> bool {
        let chat = chat_of_pane(self.layout(), pane);
        let is_away = chat.is_some_and(|chat| (self.standing)(&chat) == Standing::Away);
        is_away && self.is_out_of_reach(pane)
    }

    pub(crate) fn compared(
        &mut self,
        pane: &PaneId,
        cx: &Context<'_, Self>,
    ) {
        if self.editors.is_comparing(pane) {
            return;
        }
        self.tried.remove(pane);
        self.save_waiting(cx);
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use editorview::FakeDocuments;
    use gpui::TestAppContext;
    use layout::Layout;

    use crate::test_support::screen::Screen;

    type End = (fn(&mut Screen<'_>), bool);
    type Kept = (Rc<FakeDocuments>, Layout);

    fn left(screen: Screen<'_>) -> Kept {
        let documents = Rc::<FakeDocuments>::clone(&screen.documents);
        let kept = (documents, screen.saved());
        drop(screen);
        kept
    }

    fn with_kept_words(cx: &mut TestAppContext) -> Kept {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.type_into_file("x");
        screen.go_offline();
        screen.save();
        left(screen)
    }

    #[gpui::test]
    fn kept_words_stand_in_the_file_at_once_without_a_connection(cx: &mut TestAppContext) {
        let kept = with_kept_words(cx);
        let mut screen = Screen::started_away(cx, kept);
        assert_eq!(screen.text_of("a.rs"), "xsaved");
        assert!(screen.is_marked("a.rs"));
        screen.type_into_file("y");
        let typed = screen.text_of("a.rs");
        assert_eq!(typed.len(), "xysaved".len(), "{typed}");
        screen.come_back();
        assert_eq!(screen.written().as_deref(), Some(typed.as_str()));
        assert!(!screen.is_marked("a.rs"));
        assert_eq!(screen.toasts(), [] as [String; 0]);
    }

    #[gpui::test]
    fn kept_words_over_a_file_changed_meanwhile_wait_for_the_person(cx: &mut TestAppContext) {
        let kept = with_kept_words(cx);
        kept.0.holding("a.rs", "newer");
        let mut screen = Screen::started_away(cx, kept);
        assert_eq!(screen.text_of("a.rs"), "xsaved");
        screen.come_back();
        assert_eq!(screen.written(), None, "nothing is overwritten unasked");
        let said = screen.toasts();
        assert_eq!(said.len(), 1, "{said:?}");
        assert!(said[0].contains("on-disk version"), "{said:?}");
        assert_eq!(screen.text_of("a.rs"), "xsaved");
        assert!(screen.is_marked("a.rs"));
        screen.save();
        assert_eq!(screen.written().as_deref(), Some("xsaved"));
    }

    #[gpui::test]
    fn a_file_never_loaded_says_so_until_the_computer_is_back(cx: &mut TestAppContext) {
        for name in ["a.rs", "notes.md"] {
            let mut screen = Screen::open(cx);
            screen.open_file(name);
            let kept = left(screen);
            let mut screen = Screen::started_away(cx, kept);
            let said = screen.words_of("not loaded");
            assert_eq!(
                said, "This file can't be loaded now, It opens when Studio is back.",
                "{name}"
            );
            assert!(!screen.is_marked(name));
            screen.tap_in_code();
            assert!(!screen.is_typing(), "nothing takes words");
            screen.come_back();
            assert!(!screen.is_seen("not loaded"), "{name}");
        }
    }

    #[gpui::test]
    fn a_file_waits_quietly_until_the_computer_is_known_to_be_away(cx: &mut TestAppContext) {
        const ENDS: [End; 2] = [(|it| it.come_back(), false), (|it| it.stay_away(), true)];
        for (ends, is_told) in ENDS {
            let mut screen = Screen::open(cx);
            screen.open_file("a.rs");
            let kept = left(screen);
            let mut screen = Screen::started_connecting(cx, kept);
            assert!(!screen.is_seen("not loaded"), "nothing is known yet");
            screen.tap_in_code();
            assert!(!screen.is_typing(), "nothing takes words");
            ends(&mut screen);
            assert_eq!(screen.is_seen("not loaded"), is_told);
        }
    }

    #[gpui::test]
    fn kept_words_wait_for_no_connection(cx: &mut TestAppContext) {
        let kept = with_kept_words(cx);
        let mut screen = Screen::started_connecting(cx, kept);
        assert_eq!(screen.text_of("a.rs"), "xsaved");
        assert!(screen.is_marked("a.rs"));
    }
}
