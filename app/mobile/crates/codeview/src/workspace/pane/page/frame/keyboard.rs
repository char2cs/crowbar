use std::mem;

use gpui::Context;
use panehost::{Keyboard, VisiblePane};
use protocol::PaneId;
use stage::Page;
use stageview::WebPlace;
use webview::KeyboardMotion;

use crate::workspace::Workspace;
use crate::workspace::part::trouble::Trouble as _;

const END_THE_WRITING: &str = "document.activeElement?.blur()";

impl Workspace {
    pub fn give_keyboard_to(
        &mut self,
        page: Option<Page>,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = page.and_then(|page| self.pane_on(page));
        let holder = page.and(self.dialog().or(shown));
        let is_drawn = |pane: &_| self.editors.draws(pane) || self.terminals.is_terminal(pane);
        let keys = holder
            .filter(|pane| !is_drawn(pane))
            .map_or(Keyboard::Shell, Keyboard::Panel);
        self.hold_keyboard(keys, cx);
    }

    pub(crate) fn hold_keyboard(
        &mut self,
        keys: Keyboard,
        cx: &mut Context<'_, Self>,
    ) {
        if self.pages.keys == keys {
            return;
        }
        let held = mem::replace(&mut self.pages.keys, keys);
        if let Keyboard::Panel(page) = held {
            self.end_the_writing_in(&page);
        }
        self.sync(cx);
    }

    fn end_the_writing_in(
        &self,
        page: &PaneId,
    ) {
        if let Ok(handle) = self.pages.host.handle(page) {
            handle.eval(END_THE_WRITING).or_tell("leaving a page");
        }
    }

    pub fn place_with_keyboard(
        &mut self,
        page: Page,
        place: WebPlace,
        motion: KeyboardMotion,
    ) {
        if let Some(held) = self.pages.place_on(page) {
            *held = Some(place);
        }
        self.move_with_keyboard(self.visible_on(page), motion);
    }

    pub(super) fn move_with_keyboard(
        &mut self,
        visible: Option<VisiblePane>,
        motion: KeyboardMotion,
    ) {
        if let Some(visible) = visible {
            self.tell_pages(|pages| pages.move_with_keyboard(&visible, motion));
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use panehost::{FOLLOWS, PRESSED};

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_chat_moves_with_the_keyboard_and_stays_there(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.place_the_chat(600.0);
        screen.raise_the_keyboard((300.0, 300.0));
        assert_eq!(screen.moves_of_the_chat(), [600.0, 300.0]);
        screen.show_thread("t1");
        assert_eq!(screen.moves_of_the_chat().last(), Some(&300.0));
    }

    #[gpui::test]
    fn a_chat_that_follows_the_height_keeps_its_size_from_thread_to_thread(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::open(cx);
        screen.place_the_chat(600.0);
        let chat = screen.chat();
        screen.page_says(&chat, FOLLOWS);
        screen.say_ready(&chat);
        screen.raise_the_keyboard((300.0, 300.0));
        assert_eq!(screen.moves_of_the_chat().last(), Some(&600.0));
        assert!(screen.told(&chat).contains("visible.height"));
        screen.show_thread("t1");
        assert_eq!(screen.moves_of_the_chat().last(), Some(&600.0));
    }

    #[gpui::test]
    fn the_keyboard_is_with_the_page_that_is_pressed_until_another_gets_it(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::open(cx);
        screen.place_the_chat(600.0);
        assert_eq!(screen.keyboard(), Keyboard::Shell);
        let chat = screen.chat();
        screen.page_says(&chat, PRESSED);
        assert_eq!(screen.keyboard(), Keyboard::Panel(chat.clone()));
        for (page, held) in [
            (Some(Page::Threads), Keyboard::Shell),
            (Some(Page::Thread), Keyboard::Panel(chat)),
            (None, Keyboard::Shell),
        ] {
            screen.give_keyboard_to(page);
            assert_eq!(screen.keyboard(), held, "{page:?}");
        }
    }

    #[gpui::test]
    fn a_page_that_loses_the_keyboard_is_no_longer_written_in(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let (chat, panel) = (screen.chat(), screen.show_panel());
        let ends =
            |screen: &Screen<'_>, page: &_| screen.told(page).matches(END_THE_WRITING).count();
        screen.page_says(&chat, PRESSED);
        screen.page_says(&chat, PRESSED);
        screen.give_keyboard_to(Some(Page::Thread));
        assert_eq!(ends(&screen, &chat), 0, "it keeps it");
        screen.page_says(&panel, PRESSED);
        assert_eq!((ends(&screen, &chat), ends(&screen, &panel)), (1, 0));
        screen.give_keyboard_to(None);
        screen.give_keyboard_to(None);
        assert_eq!((ends(&screen, &chat), ends(&screen, &panel)), (1, 1));
    }

    #[gpui::test]
    fn code_that_is_drawn_here_has_no_page_to_type_in(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.give_keyboard_to(Some(Page::Code));
        assert_eq!(screen.keyboard(), Keyboard::Shell);
    }
}
