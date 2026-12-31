use browser::{PageUpdate, PageUrl, resolve_address};
use browserbar::{BrowserBar, Event as Pressed};
use gpui::{AppContext as _, Context, Entity};
use layout::Command;
use panehost::BrowseAction;
use protocol::{PaneId, PaneState, PaneTitle};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;

const URL: &str = "url";

impl Workspace {
    pub(crate) fn is_browser(
        &self,
        pane: &PaneId,
    ) -> bool {
        let instance = self.layout().pane(pane);
        instance.is_some_and(|held| held.type_id.as_str() == browser::BROWSER_PANE_TYPE)
    }

    pub(crate) fn bar_of(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> Entity<BrowserBar> {
        if let Some((bar, _)) = self.pages.bars.get(pane) {
            return bar.clone();
        }
        let state = self.layout().pane(pane).map(|held| held.state.as_value());
        let address = state.and_then(|state| state.get(URL)?.as_str());
        let address = address.unwrap_or_default().to_owned();
        let bar = cx.new(|cx| {
            let mut bar = BrowserBar::for_touch(cx);
            bar.set_address(&address, cx);
            bar
        });
        let of = pane.clone();
        let heard = cx.subscribe(&bar, move |this, _, event, cx| {
            this.bar_pressed(&of, event, cx);
        });
        self.pages.bars.insert(pane.clone(), (bar.clone(), heard));
        bar
    }

    pub(crate) fn browsed(
        &mut self,
        pane: &PaneId,
        update: PageUpdate,
        cx: &mut Context<'_, Self>,
    ) {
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

    fn went_to(
        &mut self,
        pane: &PaneId,
        url: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if PageUrl::is_blank(url) {
            return;
        }
        self.bar_of(pane, cx)
            .update(cx, |bar, cx| bar.set_address(url, cx));
        let state = PaneState::new(serde_json::json!({ URL: url }));
        let Some(state) = state.or_tell("remembering an address") else {
            return;
        };
        let pane = pane.clone();
        self.layout
            .apply(Command::SetPaneState { pane, state })
            .or_tell("remembering an address");
        cx.emit(Event::Changed);
    }

    fn bar_pressed(
        &mut self,
        pane: &PaneId,
        event: &Pressed,
        cx: &mut Context<'_, Self>,
    ) {
        let action = match event {
            Pressed::Go(typed) => self.address_of(typed).map(BrowseAction::Go),
            Pressed::Back => Some(BrowseAction::Back),
            Pressed::Forward => Some(BrowseAction::Forward),
            Pressed::Reload => Some(BrowseAction::Reload),
            _ => None,
        };
        if let Some(action) = action {
            let driven = self.pages.host.browse(pane, &action);
            driven.or_tell("moving a browser");
        }
        self.sync(cx);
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

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_browser_remembers_where_it_went(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open browser");
        let pane = screen.shown_pane();
        for (went, remembered) in [
            ("https://a.test/", "https://a.test/"),
            ("about:blank", "https://a.test/"),
        ] {
            screen.browsed_to(&pane, went);
            let state = screen.state_of(&pane);
            assert_eq!(state["url"], remembered, "{went}");
        }
    }
}
