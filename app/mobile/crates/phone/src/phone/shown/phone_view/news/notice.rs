use std::time::Duration;

use gpui::{Context, SharedString, Task, Window};
use sidebar::HostState;

use crate::phone::shown::phone_view::PhoneView;

const PATIENCE: Duration = Duration::from_millis(500);

impl PhoneView {
    pub(crate) fn tell_of_a_lost_host(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let lost = self.lost_host().filter(|_| self.arrival.is_none());
        let told = self.lost.as_ref().map(|(name, _)| name);
        if lost.is_some() && lost.as_ref() == told {
            return;
        }
        self.stage.update(cx, |stage, cx| stage.tell(None, cx));
        self.lost = lost.map(|name| (name, Self::wait_for_it(window, cx)));
    }

    fn wait_for_it(
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Task<()> {
        cx.spawn_in(window, async move |view, cx| {
            cx.background_executor().timer(PATIENCE).await;
            let told = view.update(cx, Self::tell_that_it_reconnects);
            told.unwrap_or_default();
        })
    }

    pub(crate) fn is_patient(&self) -> bool {
        self.lost.as_ref().is_some_and(|(_, wait)| !wait.is_ready())
    }

    fn tell_that_it_reconnects(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let text = self
            .lost_host()
            .map(|name| format!("Reconnecting to {name}"));
        let text = text.map(SharedString::from);
        self.stage.update(cx, |stage, cx| stage.tell(text, cx));
        cx.notify();
    }

    fn lost_host(&self) -> Option<String> {
        let host = self.chosen_host()?;
        let is_lost = matches!(
            host.state,
            HostState::Down | HostState::Probing | HostState::NoLiveStream | HostState::Unknown
        );
        is_lost.then_some(host.name)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open_with;

    #[gpui::test]
    fn a_host_that_stays_away_is_told_and_forgotten_with_the_next(cx: &mut TestAppContext) {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::on_down_host());
        assert!(
            opened.window.debug_bounds("notice").is_none(),
            "not at once"
        );
        opened.wait(PATIENCE);
        assert!(opened.window.debug_bounds("notice").is_some());
        opened.open_the_hosts();
        opened.press("rail-host-local");
        assert!(opened.window.debug_bounds("notice").is_none());
    }

    #[gpui::test]
    fn the_next_host_that_is_away_is_told_by_its_own_name(cx: &mut TestAppContext) {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::on_down_host());
        opened.all_are(HostState::Down);
        opened.wait(PATIENCE);
        assert_eq!(opened.part_label("notice"), "Reconnecting to devbox");
        opened.open_the_hosts();
        opened.press("rail-host-local");
        opened.wait(PATIENCE);
        assert_eq!(opened.part_label("notice"), "Reconnecting to This computer");
    }

    #[gpui::test]
    fn a_host_that_took_the_key_away_is_not_said_to_come_back(cx: &mut TestAppContext) {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::on_down_host());
        opened.wait(PATIENCE);
        assert!(opened.window.debug_bounds("notice").is_some());
        opened.all_are(HostState::NeedsRepair);
        opened.wait(PATIENCE);
        assert!(opened.window.debug_bounds("notice").is_none());
    }

    #[gpui::test]
    fn a_host_that_stays_away_is_waited_for_no_longer_than_it_takes_to_tell(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::on_down_host());
        opened.frame();
        assert_eq!(opened.rested(), 0, "it may be back at once");
        opened.wait(PATIENCE);
        opened.frame();
        assert!(opened.rested() > 0, "the notice stands");
    }
}
