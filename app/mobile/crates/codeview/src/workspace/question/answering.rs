use gpui::{ClipboardItem, Context, Window};
use protocol::PaneId;
use sheet::Answer;

use crate::look::button::AGREE;
use crate::workspace::Workspace;
use crate::workspace::pane::document::tools::tool::Tool;
use crate::workspace::part::event::Event;
use crate::workspace::question::asking::{COPY, DISCARD, OPEN_HERE, OPEN_OUTSIDE};
use crate::workspace::question::edit::Edit;
use crate::workspace::question::inquiry::Inquiry;
use crate::workspace::question::page_menu::path_of;

impl Workspace {
    pub fn answer(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match answer {
            Answer::PressButton {
                alert,
                button,
                text,
            } => {
                let said = (
                    alert.as_str(),
                    button.as_str(),
                    text.as_deref().unwrap_or_default(),
                );
                self.alert_answered(said, window, cx);
            },
            Answer::PickEntry { menu, entry } => self.menu_answered((menu, entry), window, cx),
            Answer::AddFiles { files } => self.change_upload(files.clone(), "", cx),
            Answer::RemoveFile { file } => self.change_upload(Vec::new(), file, cx),
            Answer::Attach => self.upload(cx),
            Answer::Closed { id } => self.leave_question(id, cx),
            Answer::MenuClosed { menu } => self.menu_closed(menu, cx),
            Answer::Shortcut { id } if Tool::of_id(id) == Some(Tool::Find) => {
                self.find_by_key(window, cx);
            },
            Answer::Press { id } | Answer::Shortcut { id } => self.key_pressed(id, cx),
            Answer::Return => self.take_the_size_back(cx),
            _ => {},
        }
    }

    fn menu_closed(
        &mut self,
        menu: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(Inquiry::EditFile { pane, .. }) = self.questions.take(menu) {
            self.close_edit_menu(&pane, cx);
        }
    }

    fn alert_answered(
        &mut self,
        said: (&str, &str, &str),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (alert, button, text) = said;
        let Some(inquiry) = self.questions.take(alert) else {
            return;
        };
        match (inquiry, button) {
            (Inquiry::Unsaved(pane), AGREE) => {
                self.closing.insert(pane.clone());
                self.save_pane(&pane, window, cx);
            },
            (Inquiry::Unsaved(pane), DISCARD) => {
                self.editors.discard_draft(&pane);
                self.close_at_once(pane, cx);
            },
            (Inquiry::File(inquiry), AGREE) => self.file_agreed(inquiry, text, cx),
            (Inquiry::Recreate(pane), AGREE) => self.editors.recreate(&pane, cx),
            (Inquiry::Name(pane, _), AGREE) => self.name_file(&pane, text, cx),
            (Inquiry::Line(pane), AGREE) => self.go_to_line((&pane, text), window, cx),
            (Inquiry::Recreate(pane) | Inquiry::Name(pane, _), _) => {
                self.closing.remove(&pane);
            },
            _ => {},
        }
    }

    fn menu_answered(
        &mut self,
        (menu, entry): (&str, &str),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match self.questions.take(menu) {
            Some(Inquiry::Link { pane, url, .. }) => self.link_chosen((&pane, url), entry, cx),
            Some(Inquiry::EditFile { pane, .. }) => {
                self.edit_file((&pane, Edit::of_id(entry)), window, cx);
            },
            Some(Inquiry::EditTerminal { page, .. }) => {
                let edit = Edit::of_id(entry);
                let chosen = page.upgrade().zip(edit).into_iter();
                chosen.for_each(|(page, edit)| page.update(cx, |page, cx| page.edit(edit, cx)));
            },
            Some(Inquiry::PageMenu(ask)) => ask.answer(path_of(entry)),
            Some(_) => {},
            None => self.row_answered((menu, entry), window, cx),
        }
    }

    fn row_answered(
        &mut self,
        (row, entry): (&str, &str),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match self.held_pane(row).zip(Tool::of_id(entry)) {
            Some(chosen) => self.use_tool(chosen, window, cx),
            None => self.file_picked((row, entry), cx),
        }
    }

    fn link_chosen(
        &mut self,
        (pane, url): (&PaneId, String),
        choice: &str,
        cx: &mut Context<'_, Self>,
    ) {
        match choice {
            COPY => cx.write_to_clipboard(ClipboardItem::new_string(url)),
            _ if self.refuses_loopback(pane, &url, cx) => {},
            OPEN_OUTSIDE => cx.emit(Event::OpenLink(url)),
            OPEN_HERE => self.open_browser(Some(&url), cx),
            _ => {},
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_link_in_a_terminal_goes_where_the_person_sends_it(cx: &mut TestAppContext) {
        let cases = [
            (
                "open-outside",
                "https://a.test/",
                Some("https://a.test/"),
                1,
            ),
            ("open-here", "https://a.test/", None, 2),
            ("open-outside", "http://localhost:3000/", None, 1),
        ];
        for (choice, url, outside, tabs) in cases {
            let mut screen = Screen::open(cx);
            screen.press("open terminal");
            screen.link_tapped(url);
            screen.pick(choice);
            assert_eq!(screen.link_opened().as_deref(), outside, "{url}");
            assert_eq!(screen.tabs().len(), tabs, "{choice} {url}");
        }
    }
}
