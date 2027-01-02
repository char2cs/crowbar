use std::time::Duration;

use gpui::{Context, Task};
use sheet::Request;
use sidebar::{Host, HostState};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::news::outage::Outage;
use crate::phone::swift::said::capsule::label;

const PATIENCE: Duration = Duration::from_secs(1);
const GLAD: Duration = Duration::from_millis(1900);

impl PhoneView {
    pub(crate) fn follow_the_connection(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let host = self
            .chosen_host()
            .filter(|_| self.shown_arrival(cx).is_none());
        let was = self.outage.take();
        let is_told = was.as_ref().and_then(Outage::link).is_some();
        let said = was.as_ref().and_then(said);
        let next = match host {
            Some(host) if self.is_lost(&host) => {
                let on = was.and_then(|was| was.goes_on(host.clone()));
                Some(on.unwrap_or_else(|| Self::patient_with(host, cx)))
            },
            Some(host) if is_told && host.state == HostState::Up => {
                was.and_then(|was| Self::over(was, host, cx))
            },
            _ => None,
        };
        self.stand_with(next, said.as_deref());
    }

    pub(crate) fn is_patient(&self) -> bool {
        let link = self.outage.as_ref().map(Outage::link);
        link.is_some_and(|link| link.is_none())
    }

    fn stand_with(
        &mut self,
        outage: Option<Outage>,
        was: Option<&str>,
    ) {
        let news = outage.as_ref().and_then(said);
        if let Some(text) = news.filter(|news| Some(news.as_str()) != was) {
            self.ports.voice.say(&Request::Announce { text });
        }
        self.outage = outage;
    }

    fn patient_with(
        host: Host,
        cx: &Context<'_, Self>,
    ) -> Outage {
        let tell = after(PATIENCE, Self::tell_that_it_reconnects, cx);
        Outage::patient(host, tell)
    }

    fn over(
        was: Outage,
        host: Host,
        cx: &Context<'_, Self>,
    ) -> Option<Outage> {
        if !was.is_of(&host) {
            return None;
        }
        if was.is_over() {
            return Some(was);
        }
        let forget = after(GLAD, Self::forget_the_loss, cx);
        Some(Outage::over(host, forget))
    }

    fn tell_that_it_reconnects(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let told = self.outage.take().map(Outage::told);
        self.stand_with(told, None);
        cx.notify();
    }

    fn forget_the_loss(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.outage = None;
        cx.notify();
    }

    fn is_lost(
        &self,
        host: &Host,
    ) -> bool {
        match host.state {
            HostState::Probing | HostState::NoLiveStream | HostState::Unknown => true,
            HostState::Down => !self.ports.places.projects_on(&host.id).is_empty(),
            _ => false,
        }
    }
}

fn said(outage: &Outage) -> Option<String> {
    outage.link().map(|link| label((link, outage.name())))
}

fn after(
    time: Duration,
    then: impl FnOnce(&mut PhoneView, &mut Context<'_, PhoneView>) + 'static,
    cx: &Context<'_, PhoneView>,
) -> Task<()> {
    cx.spawn(async move |view, cx| {
        cx.background_executor().timer(time).await;
        view.update(cx, then).unwrap_or_default();
    })
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::{Capsule, Link};
    use sidebar::DemoShell;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open_with};

    fn lost(cx: &mut TestAppContext) -> Opened {
        let demo = DemoShell::on_down_host();
        let mut opened = open_with(cx, (Route::default(), px(402.0)), demo);
        assert_eq!(opened.capsule(), None, "not at once");
        opened.wait(PATIENCE);
        opened
    }

    fn link(opened: &Opened) -> Option<Link> {
        opened.capsule().map(|capsule| capsule.link)
    }

    #[gpui::test]
    fn a_computer_that_stays_away_is_told_by_its_name(cx: &mut TestAppContext) {
        let opened = lost(cx);
        let Some(Capsule {
            link, word, name, ..
        }) = opened.capsule()
        else {
            panic!("nothing stands");
        };
        assert_eq!(link, Link::Reconnecting);
        assert_eq!((word.as_str(), name.as_str()), ("Reconnecting", "devbox"));
        assert_eq!(opened.announced(), ["Reconnecting to devbox"]);
    }

    #[gpui::test]
    fn a_computer_that_is_back_is_told_for_a_moment(cx: &mut TestAppContext) {
        let mut opened = lost(cx);
        opened.all_are(HostState::Up);
        assert_eq!(link(&opened), Some(Link::Connected));
        opened.change();
        opened.wait(GLAD.saturating_sub(Duration::from_millis(1)));
        assert_eq!(link(&opened), Some(Link::Connected));
        opened.wait(Duration::from_millis(1));
        opened.settle();
        assert_eq!(opened.capsule(), None);
        let said = ["Reconnecting to devbox", "Connected to devbox"];
        assert_eq!(opened.announced(), said);
    }

    #[gpui::test]
    fn a_connection_that_breaks_again_meanwhile_is_told_at_once(cx: &mut TestAppContext) {
        let mut opened = lost(cx);
        opened.all_are(HostState::Up);
        opened.all_are(HostState::Probing);
        assert_eq!(link(&opened), Some(Link::Reconnecting));
        opened.wait(GLAD);
        assert_eq!(link(&opened), Some(Link::Reconnecting));
    }

    #[gpui::test]
    fn a_short_loss_shows_nothing_and_nothing_afterwards(cx: &mut TestAppContext) {
        for (lost, told) in [(0, 0), (250, 0), (750, 0), (1750, 2)] {
            let demo = DemoShell::on_down_host();
            let mut opened = open_with(cx, (Route::default(), px(402.0)), demo);
            opened.wait(Duration::from_millis(lost));
            assert_eq!(opened.capsule().is_some(), told > 0, "{lost} ms");
            opened.all_are(HostState::Up);
            opened.wait(PATIENCE);
            assert_eq!(opened.announced().len(), told, "{lost} ms");
        }
    }

    #[gpui::test]
    fn another_lost_computer_takes_the_name_in_its_place(cx: &mut TestAppContext) {
        let mut opened = lost(cx);
        opened.desk.state.set(Some(HostState::Probing));
        opened.show_host("local");
        let told = opened.capsule().expect("it still stands");
        assert_eq!(told.name, "This computer");
        assert_eq!(told.link, Link::Reconnecting);
        assert_eq!(opened.announced().len(), 2);
    }

    #[gpui::test]
    fn a_computer_that_has_a_page_of_its_own_has_no_capsule(cx: &mut TestAppContext) {
        for state in [HostState::NeedsRepair, HostState::UpdateRequired] {
            let mut opened = lost(cx);
            opened.all_are(state);
            opened.wait(PATIENCE);
            assert_eq!(opened.capsule(), None, "{state:?}");
        }
        let demo = DemoShell::on_empty_host();
        let mut opened = open_with(cx, (Route::default(), px(402.0)), demo);
        opened.wait(PATIENCE);
        assert_eq!(opened.capsule(), None, "nothing was read");
    }

    #[gpui::test]
    fn another_computer_that_answers_is_not_said_to_be_back(cx: &mut TestAppContext) {
        let mut opened = lost(cx);
        opened.open_the_hosts();
        opened.press("rail-host-local");
        assert_eq!(opened.capsule(), None);
        assert_eq!(opened.announced(), ["Reconnecting to devbox"]);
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
        assert!(opened.rested() > 0, "the capsule stands");
    }
}
