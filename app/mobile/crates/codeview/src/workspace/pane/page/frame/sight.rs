use gpui::{Bounds, Context, Pixels};
use protocol::PaneId;
use stageview::WebPlace;

use crate::workspace::Workspace;
use crate::workspace::pane::page::frame::placing::within;
use crate::workspace::pane::page::pages::Pages;

const PLACED_PAGES: usize = 4;

impl Workspace {
    pub fn wait_at(
        &mut self,
        room: Bounds<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let room = Some(within(room));
        if self.pages.waiting != room {
            self.pages.waiting = room;
            self.sync(cx);
        }
    }

    #[must_use]
    pub fn is_in_sight(
        &self,
        pane: &PaneId,
    ) -> bool {
        let pages = [
            self.chat_place(),
            self.tab_place(),
            self.panel_place(),
            self.dialog_place(),
        ];
        let mut seen = pages.into_iter().zip(self.pages.sights());
        seen.any(|(page, is_seen)| is_seen && page.is_some_and(|page| page.pane == *pane))
    }
}

impl Pages {
    pub(super) fn sights(&self) -> [bool; PLACED_PAGES] {
        let dialog = self.dialog.as_ref().and_then(|(_, place)| *place);
        [self.chat, self.code, self.panel, dialog].map(is_seen)
    }
}

fn is_seen(place: Option<WebPlace>) -> bool {
    place.is_some_and(|place| !place.seen.is_empty())
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use stage::Page;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_page_is_in_sight_only_while_it_is_on_screen(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("one.md");
        let page = screen.shown_page();
        assert!(screen.is_in_sight(&page));
        screen.turn_away(Page::Code);
        assert!(!screen.is_in_sight(&page));
    }
}
