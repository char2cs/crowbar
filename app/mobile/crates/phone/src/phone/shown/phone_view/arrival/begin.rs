use std::rc::Rc;

use gpui::{App, AppContext as _, Context, Window};
use protocol::HostId;
use sheet::Request;
use stageview::Cover;
use transport::PairingLink;
use welcome::{Parts, Start};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::arrival::Arrival;
use crate::phone::shown::phone_view::arrival::arrival_cover::ArrivalCover;
use crate::phone::shown::phone_view::arrival::arrived_spaces::ArrivedSpaces;

const ADD_HOST: &str = "rail-add-host";
const PAIR_AGAIN: &str = "press pair-again";

impl PhoneView {
    pub(crate) fn shown_arrival(
        &self,
        cx: &App,
    ) -> Option<&Arrival> {
        let is_covered = self.stage.read(cx).is_covered();
        self.arrival.as_ref().filter(|_| is_covered)
    }

    pub(crate) fn welcome_the_first_host(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.ports.places.hosts().is_empty() {
            self.begin(Start::First, window, cx);
        }
    }

    pub(crate) fn add_host(
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        Self::with_place_of(ADD_HOST.to_owned(), window, cx, |view, from, window, cx| {
            view.begin(Start::Add { from }, window, cx);
        });
    }

    pub(crate) fn pair_again(
        host: &sidebar::HostId,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let host = match HostId::new(host.as_str()) {
            Ok(host) => host,
            Err(error) => return tracing::error!(%error, "this host cannot be paired again"),
        };
        let begin = |view: &mut Self, from, window: &Window, cx: &mut Context<'_, Self>| {
            view.begin(Start::Again { host, from }, window, cx);
        };
        Self::with_place_of(PAIR_AGAIN.to_owned(), window, cx, begin);
    }

    pub(crate) fn follow_link(
        &mut self,
        link: &str,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let link = match PairingLink::parse(link) {
            Ok(link) => link,
            Err(error) => {
                return tracing::info!(%error, "a link that opened the app pairs nothing");
            },
        };
        self.welcome_the_first_host(window, cx);
        self.begin(Start::Link, window, cx);
        if let Some(arrival) = &self.arrival {
            arrival.ask_about(link, cx);
        }
    }

    fn begin(
        &mut self,
        start: Start,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.arrival.is_some() {
            return;
        }
        self.ports.voice.say(&Request::CloseSheets);
        self.finish_the_dialog(None, window, cx);
        let (transport, runtime) = self.ports.hosts.line();
        let spaces = ArrivedSpaces {
            places: Rc::clone(&self.ports.places),
            hosts: Rc::clone(&self.ports.hosts),
        };
        let only_asks = matches!(start, Start::Link);
        let parts = Parts {
            transport,
            runtime,
            spaces: Rc::new(spaces),
            device: self.ports.device.clone(),
            safe_area: Rc::clone(&self.ports.safe_area),
            start,
        };
        let view = cx.new(|cx| welcome::View::new(parts, cx));
        let heard = cx.subscribe_in(&view, window, |view, _, event, window, cx| {
            view.hear_arrival(event, window, cx);
        });
        self.arrival = Some(Arrival {
            view,
            lands_in: None,
            _heard: heard,
        });
        if !only_asks {
            self.lay_the_arrival(window, cx);
        }
    }

    pub(super) fn lay_the_arrival(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let arrival = self.arrival.as_ref();
        let view = arrival.map(|arrival| arrival.view.clone());
        let cover = view.map(|view| Rc::new(ArrivalCover(view)) as Rc<dyn Cover>);
        self.stage.update(cx, |stage, cx| stage.cover(cover, cx));
        cx.defer_in(window, |view, window, cx| {
            view.give_the_keyboard_to_the_shown_page(window, cx);
        });
        self.follow(window, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::HostState;

    use crate::phone::route::Route;
    use crate::phone::shown::phone_view::panels::test_support::{SETTINGS_KEY, sheet};
    use crate::phone::shown::test_support::opened::{Opened, open};

    const LINK: &str = "crowbar://pair?a=127.0.0.1:1&c=482913&f=abababababababababababababababababababababababababababababababab&n=Studio%20Mac";
    const ASKED: &str = "Connect to Studio Mac?";

    fn is_welcomed(opened: &mut Opened) -> bool {
        opened.window.debug_bounds("cover").is_some()
    }

    #[gpui::test]
    fn one_who_adds_no_host_after_all_finds_what_was_there(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.open_the_hosts();
        opened.press_part("rail-add-host");
        assert!(is_welcomed(&mut opened));
        assert!(opened.window.debug_bounds("rail").is_none());
        opened.press_part("back");
        assert!(!is_welcomed(&mut opened));
        assert!(opened.window.debug_bounds("rail").is_some());
        assert_eq!(opened.adopted(), []);
    }

    #[gpui::test]
    fn the_first_launch_stands_on_the_ground_of_the_threads(cx: &mut TestAppContext) {
        for mode in ["light", "dark"] {
            let mut opened = open(cx, (Route::default(), px(402.0)));
            opened.choose(None, Some(mode));
            opened.settle();
            let threads = opened.page_ground();
            assert!(threads.is_some(), "{mode}");
            opened.unpair();
            opened.settle();
            assert!(is_welcomed(&mut opened), "{mode}");
            assert_eq!(opened.page_ground(), threads, "{mode}");
        }
    }

    #[gpui::test]
    fn a_link_from_outside_asks_first(cx: &mut TestAppContext) {
        let cases = [("https://example.com", None), (LINK, Some(ASKED))];
        for (link, asked) in cases {
            let mut opened = open(cx, (Route::default(), px(402.0)));
            opened.open_link(link);
            let title = opened.alert().map(|alert| alert.title);
            assert_eq!(title.as_deref(), asked);
            assert!(!is_welcomed(&mut opened), "nothing lies over the list");
        }
    }

    #[gpui::test]
    fn a_link_closes_the_sheets_before_it_asks(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.tell(SETTINGS_KEY);
        assert!(sheet(&opened).is_some());
        opened.open_link(LINK);
        assert_eq!(sheet(&opened), None);
        let title = opened.alert().map(|alert| alert.title);
        assert_eq!(title.as_deref(), Some(ASKED), "it comes after the closing");
    }

    #[gpui::test]
    fn a_link_that_is_turned_down_leaves_nothing_open(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let (button, glass) = (opened.button_at(), opened.glass());
        assert!(button.is_some() && !glass.is_empty());
        opened.open_link(LINK);
        opened.settle();
        assert_eq!((opened.button_at(), opened.glass()), (button, glass));
        opened.press_alert("Cancel", None);
        opened.settle();
        assert!(!is_welcomed(&mut opened));
        assert!(opened.button_at().is_some());
        assert!(opened.window.debug_bounds("page-threads").is_some());
    }

    #[gpui::test]
    fn a_link_joins_the_welcome_that_is_open(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.unpair();
        opened.open_link(LINK);
        assert_eq!(
            opened.alert().map(|alert| alert.title).as_deref(),
            Some(ASKED)
        );
        opened.press_alert("Cancel", None);
        opened.settle();
        assert!(is_welcomed(&mut opened), "there is still no host");
    }

    #[gpui::test]
    fn a_key_that_was_taken_away_leads_to_pairing_the_same_host_again(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.all_are(HostState::NeedsRepair);
        opened.press_part("press pair-again");
        assert!(is_welcomed(&mut opened));
        let told = opened.ear.view.read_with(&opened.window, |view, cx| {
            let arrival = view.arrival.as_ref().map(|arrival| arrival.view.read(cx));
            format!("{arrival:?}")
        });
        assert!(told.contains("Again") && told.contains("local"), "{told}");
    }
}
