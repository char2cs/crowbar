use std::time::Duration;

use gpui::{Context, SharedString, Window};
use sidebar::HostState;

use crate::phone::shown::phone_view::PhoneView;

const PATIENCE: Duration = Duration::from_millis(500);

impl PhoneView {
    pub(super) fn tell_of_a_lost_host(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let is_lost = self.lost_host().is_some();
        if !is_lost {
            self.lost = None;
            self.stage.update(cx, |stage, cx| stage.tell(None, cx));
            return;
        }
        if self.lost.is_some() {
            return;
        }
        self.lost = Some(cx.spawn_in(window, async move |view, cx| {
            cx.background_executor().timer(PATIENCE).await;
            let told = view.update(cx, Self::tell_that_it_reconnects);
            told.unwrap_or_default();
        }));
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
        let mut route = Route::default();
        route.enter_host("devbox");
        let mut opened = open_with(cx, (route, px(402.0)), DemoShell::rich());
        assert!(
            opened.window.debug_bounds("notice").is_none(),
            "not at once"
        );
        opened.wait(PATIENCE);
        assert!(opened.window.debug_bounds("notice").is_some());
        opened.press("hosts-threads-0");
        opened.press("rail-host-local");
        assert!(opened.window.debug_bounds("notice").is_none());
    }
}
