use stage::Page;

use crate::workspace::Workspace;
use crate::workspace::file::acting::COPIED;
use crate::workspace::file::carried::sharing::{AWAY, SHARING};
use crate::workspace::file::working::FAILED;

const OF_THE_FILES: [&str; 4] = [COPIED, AWAY, SHARING, FAILED];
const PAGES: [Page; 2] = [Page::Thread, Page::Files];

impl Workspace {
    #[must_use]
    pub fn page_of_message(
        &self,
        key: &str,
    ) -> Page {
        if OF_THE_FILES.contains(&key) {
            return Page::Files;
        }
        let names = |page: &Page| {
            let pane = self.pane_on(*page);
            pane.is_some_and(|pane| key.contains(pane.as_str()))
        };
        PAGES.into_iter().find(names).unwrap_or(Page::Code)
    }

    #[must_use]
    pub fn message_box_room(&self) -> f32 {
        let height = self.chat().and_then(|chat| self.pages.docks.get(&chat));
        let height = height
            .copied()
            .and_then(|height| u16::try_from(height).ok());
        height.map_or(0.0, f32::from)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_message_belongs_to_the_page_it_is_about(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let (chat, panel) = (screen.chat(), screen.show_panel());
        let cases = [
            (format!("page:{chat}:push"), Page::Thread),
            (format!("page:{panel}:push"), Page::Files),
            (FAILED.to_owned(), Page::Files),
            ("save:another".to_owned(), Page::Code),
            ("terminal".to_owned(), Page::Code),
        ];
        for (key, page) in cases {
            let found = screen.read(|workspace| workspace.page_of_message(&key));
            assert_eq!(found, page, "{key}");
        }
    }

    #[gpui::test]
    fn the_message_box_has_the_room_its_page_told_last(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let chat = screen.chat();
        for (said, room) in [("152", 152.0), ("96", 96.0), ("0", 0.0)] {
            let frame = format!(r#"{{"sdk":1,"kind":"pane.setDock","height":{said}}}"#);
            screen.page_says(&chat, &frame);
            let told = screen.read(Workspace::message_box_room);
            assert!((told - room).abs() < f32::EPSILON, "{said}");
        }
    }
}
