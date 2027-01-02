use browser::{PageState, PageUpdate, PageUrl, resolve_address};
use browserbar::Event as Pressed;
use gpui::Context;
use panehost::{BrowseAction, HostEvent};
use protocol::PaneId;

use crate::workspace::Workspace;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
    pub(crate) fn bar_pressed(
        &mut self,
        pane: &PaneId,
        event: &Pressed,
        cx: &mut Context<'_, Self>,
    ) {
        let action = match event {
            Pressed::Go(typed) => return self.typed(pane, typed, cx),
            Pressed::Back => BrowseAction::Back,
            Pressed::Forward => BrowseAction::Forward,
            Pressed::Reload if self.failure_of(pane).is_some() => {
                return self.try_again(pane, cx);
            },
            Pressed::Reload => BrowseAction::Reload,
            _ => return,
        };
        self.drive(pane, &action);
    }

    pub(crate) fn try_again(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let asked = self.pages.visits.get(pane).map(PageState::url);
        let page = asked.and_then(|url| PageUrl::parse(url).or_tell("trying a page again"));
        if let Some(page) = page {
            self.go(pane, page, cx);
        }
    }

    fn typed(
        &mut self,
        pane: &PaneId,
        typed: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(page) = self.address_of(typed) else {
            return;
        };
        self.go(pane, page, cx);
        let pane = pane.clone();
        self.pages_did(vec![HostEvent::PageFocused { pane }], cx);
    }

    fn go(
        &mut self,
        pane: &PaneId,
        page: PageUrl,
        cx: &mut Context<'_, Self>,
    ) {
        let url = page.as_str().to_owned();
        self.browsed(pane, PageUpdate::Loading { url }, cx);
        if self.pages.host.has_view(pane) {
            self.drive(pane, &BrowseAction::Go(page));
        }
        self.sync(cx);
    }

    fn drive(
        &self,
        pane: &PaneId,
        action: &BrowseAction,
    ) {
        let driven = self.pages.host.browse(pane, action);
        driven.or_tell("moving a browser");
    }

    fn address_of(
        &self,
        typed: &str,
    ) -> Option<PageUrl> {
        let address = resolve_address(typed, &self.choices.engine)?;
        PageUrl::parse(&address).ok()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use panehost::HostEvent;
    use webview::PageEvent;

    use crate::test_support::screen::Screen;

    const PAGE: &str = "https://a.test/";

    #[gpui::test]
    fn a_typed_address_is_loaded_and_its_answer_is_seen(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for (typed, page) in [
            ("127.0.0.1:4620", "http://127.0.0.1:4620/"),
            ("example.com", "https://example.com/"),
            ("https://a.test/", PAGE),
        ] {
            screen.press("open browser");
            screen.go_to(typed);
            let pane = screen.shown_page();
            assert_eq!(screen.sent_to(&pane), page, "{typed}");
            assert_eq!(screen.seen_pages(), std::slice::from_ref(&pane), "{typed}");
            let held = HostEvent::PageFocused { pane: pane.clone() };
            assert!(screen.passed_on().contains(&held), "the keyboard goes");
            screen.let_the_keyboard_go();
            assert!(screen.is_on_its_way(), "{typed} is on its way");
            screen.web_says(&pane, PageEvent::Loading("about:blank".to_owned()));
            screen.web_says(&pane, PageEvent::Loaded("about:blank".to_owned()));
            assert!(screen.is_on_its_way(), "the blank page is not it");
            screen.web_says(&pane, PageEvent::Loading(page.to_owned()));
            screen.web_says(&pane, PageEvent::Loaded(page.to_owned()));
            assert!(!screen.is_on_its_way(), "{typed} is there");
            assert_eq!(screen.part("browser-address").value.as_deref(), Some(page));
            screen.press("new tab");
        }
    }

    #[gpui::test]
    fn an_address_typed_over_a_page_loads_in_the_same_page(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open browser");
        screen.go_to("example.com");
        let pane = screen.shown_page();
        let view = screen.view_of(&pane);
        screen.web_says(&pane, PageEvent::Loaded("https://example.com/".to_owned()));
        screen.go_to(PAGE);
        assert_eq!(screen.sent_to(&pane), PAGE);
        assert_eq!(screen.view_of(&pane), view);
    }
}
