use browser::{PageState, PageUpdate, PageUrl};
use browserbar::Progress;
use gpui::Context;
use protocol::{PaneId, PaneState, PaneTitle};

use crate::workspace::Workspace;
use crate::workspace::pane::page::browsing::URL;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
    pub(crate) fn browsed(
        &mut self,
        pane: &PaneId,
        update: PageUpdate,
        cx: &mut Context<'_, Self>,
    ) {
        if is_blank(&update) {
            return;
        }
        self.follow(pane, update.clone(), cx);
        match update {
            PageUpdate::Loading { url }
            | PageUpdate::Loaded { url }
            | PageUpdate::Moved { url } => self.went_to(pane, &url, cx),
            PageUpdate::Title { title } => {
                let title = PaneTitle::new(title).or_tell("naming a page");
                title.map_or_default(|title| self.titles.set(pane.clone(), title));
                cx.notify();
            },
            _ => {},
        }
    }

    fn follow(
        &mut self,
        pane: &PaneId,
        update: PageUpdate,
        cx: &mut Context<'_, Self>,
    ) {
        let visit = self.pages.visits.entry(pane.clone()).or_default();
        let had_failed = visit.failure().is_some();
        visit.apply(update);
        let (progress, has_failed) = (progress_of(visit), visit.failure().is_some());
        self.bar_of(pane, cx)
            .update(cx, |bar, cx| bar.set_progress(progress, cx));
        if had_failed != has_failed {
            self.sync(cx);
            cx.notify();
        }
    }

    pub(crate) fn failure_of(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let failure = self.pages.visits.get(pane)?.failure()?;
        Some(failure.to_owned())
    }

    fn went_to(
        &mut self,
        pane: &PaneId,
        url: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.bar_of(pane, cx)
            .update(cx, |bar, cx| bar.set_address(url, cx));
        let state = PaneState::new(serde_json::json!({ URL: url }));
        let Some(state) = state.or_tell("remembering an address") else {
            return;
        };
        self.keep_state((pane, state), "remembering an address", cx);
    }
}

fn progress_of(visit: &PageState) -> Progress {
    if visit.is_loading() {
        return Progress::Loading;
    }
    Progress::Resting
}

fn is_blank(update: &PageUpdate) -> bool {
    match update {
        PageUpdate::Loading { url } | PageUpdate::Loaded { url } | PageUpdate::Moved { url } => {
            PageUrl::is_blank(url)
        },
        _ => false,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use webview::PageEvent;

    use crate::test_support::screen::Screen;

    const PAGE: &str = "https://a.test/";
    const WHY: &str = "Could not connect to the server.";

    #[gpui::test]
    fn a_browser_remembers_where_it_went(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open browser");
        let pane = screen.shown_pane();
        for (went, remembered) in [(PAGE, PAGE), ("about:blank", PAGE)] {
            screen.browsed_to(&pane, went);
            let state = screen.state_of(&pane);
            assert_eq!(state["url"], remembered, "{went}");
        }
    }

    #[gpui::test]
    fn a_page_that_cannot_be_loaded_says_why_and_is_tried_again(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open browser");
        screen.go_to(PAGE);
        let pane = screen.shown_page();
        for again in ["try again", "browser-reload"] {
            screen.web_says(&pane, PageEvent::Loading(PAGE.to_owned()));
            screen.web_says(&pane, PageEvent::Unreached(WHY.to_owned()));
            assert!(screen.words_of("not loaded").ends_with(WHY));
            assert!(!screen.is_on_its_way());
            assert!(screen.seen_pages().is_empty(), "nothing lies over them");
            let before = screen.loads_of(&pane);
            screen.press(again);
            assert!(!screen.is_seen("not loaded") && screen.is_on_its_way());
            assert_eq!(screen.seen_pages(), std::slice::from_ref(&pane));
            assert_eq!(screen.sent_to(&pane), PAGE);
            assert_eq!(screen.loads_of(&pane), before + 1, "{again}");
        }
    }
}
