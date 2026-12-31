use gpui::{Context, Window};
use protocol::{PaneId, ShellFrame};

use crate::workspace::Workspace;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
    pub(crate) fn send_page_text(
        &self,
        pane: &PaneId,
        cx: &Context<'_, Self>,
    ) {
        let Some((text, revision)) = self.editors.page_text(pane, cx) else {
            return;
        };
        if self.pages.host.is_mounted(pane) {
            self.tell_page(pane, &ShellFrame::DocumentText { text, revision });
        }
    }

    pub(crate) fn send_preview_texts(
        &self,
        pane: &PaneId,
        cx: &Context<'_, Self>,
    ) {
        for preview in self.editors.previews_of(pane) {
            self.send_page_text(&preview, cx);
        }
    }

    pub(crate) fn page_edited(
        &mut self,
        (pane, edited): (&PaneId, &(String, u64)),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let edit = (pane, (edited.0.as_str(), edited.1));
        let took = self.editors.take_page_text(edit, window, cx);
        self.disk_taken(pane, took, cx);
        self.send_preview_texts(pane, cx);
    }

    pub(crate) fn tell_page(
        &self,
        pane: &PaneId,
        frame: &ShellFrame,
    ) {
        let sent = self.pages.host.send(pane, frame);
        sent.or_tell("telling a page something");
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_page_that_draws_markdown_gets_the_text_and_sends_edits_back(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("notes.md");
        let page = screen.shown_page();
        screen.say_ready(&page);
        assert!(screen.told(&page).contains("saved"), "it got the text");
        let edit = r#"{"sdk":1,"kind":"document.edit","text":"typed","revision":1}"#;
        screen.page_says(&page, edit);
        assert!(screen.is_marked("notes.md"));
        assert_eq!(screen.text_of("notes.md"), "typed");
    }
}
