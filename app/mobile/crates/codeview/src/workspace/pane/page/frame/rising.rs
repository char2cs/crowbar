use gpui::App;
use stage::Page;

use crate::workspace::Workspace;

const TO_THE_TOP: &str = include_str!("to_the_top.js");

impl Workspace {
    pub fn scroll_to_top(
        &self,
        page: Page,
        cx: &mut App,
    ) {
        let Some(pane) = self.pane_on(page) else {
            return;
        };
        self.editors.scroll_to_top(&pane, cx);
        self.terminals.scroll_to_top(&pane, cx);
        self.on_page(page, |handle| handle.eval(TO_THE_TOP));
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_page_in_front_is_led_to_its_top(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let chat = screen.chat();
        let panel = screen.show_panel();
        screen.tap_the_status_bar(Page::Files);
        assert!(screen.told(&panel).contains(TO_THE_TOP));
        assert!(!screen.told(&chat).contains(TO_THE_TOP));
        screen.tap_the_status_bar(Page::Thread);
        assert!(screen.told(&chat).contains(TO_THE_TOP));
    }

    #[gpui::test]
    fn a_file_in_front_is_led_to_its_first_line(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("long.txt", &"line\n".repeat(400));
        screen.open_path("long.txt");
        screen.scroll_code((0.0, -2_000.0));
        assert!(screen.reach_in_code().1.before > 0.0);
        screen.tap_the_status_bar(Page::Code);
        assert!(screen.reach_in_code().1.before <= 0.0);
    }
}
