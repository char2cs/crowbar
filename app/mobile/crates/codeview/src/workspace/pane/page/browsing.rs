mod driving;
mod visiting;

use browserbar::BrowserBar;
use gpui::{AppContext as _, Context, Entity};
use protocol::PaneId;

use crate::workspace::Workspace;

pub(crate) const URL: &str = "url";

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
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::PartState;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn every_part_of_the_bar_is_read_out(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open browser");
        let steps = ["browser-back", "browser-forward", "browser-reload"];
        let off =
            |screen: &mut Screen<'_>| steps.map(|step| screen.part(step).is(PartState::Disabled));
        assert_eq!(off(&mut screen), [true; 3], "no page yet");
        let pane = screen.shown_pane();
        screen.browsed_to(&pane, "https://a.test/");
        assert_eq!(off(&mut screen), [false; 3]);
        let words = steps.map(|step| screen.words_of(step));
        assert_eq!(words, ["Back", "Forward", "Reload"]);
        assert_eq!(screen.words_of("browser-address"), "Address");
    }
}
