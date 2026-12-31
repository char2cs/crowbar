use gpui::{Context, Pixels};
use panehost::Keyboard;
use protocol::VisibleHeight;
use stage::Page;
use webview::{Handle, KeyboardMotion};

use crate::workspace::Workspace;
use crate::workspace::pane::page::frame::placing::placement;
use crate::workspace::pane::page::pages::{Place, narrowed};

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
        if self.pages.keys != keys {
            self.pages.keys = keys;
            self.sync(cx);
        }
    }

    pub fn make_room(
        &mut self,
        keyboard: Pixels,
    ) {
        self.pages.is_raised = keyboard > Pixels::ZERO;
    }

    pub fn place_with_keyboard(
        &mut self,
        page: Page,
        place: Place,
        motion: KeyboardMotion,
    ) {
        if let Some(held) = self.pages.place_on(page) {
            *held = Some(place);
        }
        let move_it = |handle: &Handle| handle.place_with_keyboard(placement(place), motion);
        self.on_page(page, move_it);
        self.tell_the_chat_its_height(motion.seconds);
    }

    pub(super) fn tell_the_chat_its_height(
        &mut self,
        seconds: f64,
    ) {
        let Some((page, _)) = self.pages.chat else {
            return;
        };
        let visible = VisibleHeight {
            height: page.size.height.into(),
            duration: narrowed(seconds),
            keyboard: self.pages.is_raised,
        };
        self.tell_pages(|pages| pages.set_visible_height(visible));
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;

    const PRESSED: &str = r#"{"sdk":1,"kind":"shell.focus"}"#;

    #[gpui::test]
    fn the_chat_moves_with_the_keyboard_and_stays_there(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.place_the_chat(600.0);
        screen.raise_the_keyboard(300.0);
        assert_eq!(screen.moves_of_the_chat(), [600.0, 300.0]);
        screen.show_thread("t1");
        assert_eq!(screen.moves_of_the_chat().last(), Some(&300.0));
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
    fn code_that_is_drawn_here_has_no_page_to_type_in(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.give_keyboard_to(Some(Page::Code));
        assert_eq!(screen.keyboard(), Keyboard::Shell);
    }
}
