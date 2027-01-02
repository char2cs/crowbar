use gpui::{Context, Window};
use protocol::HostId;
use sheet::Answer;
use sidebar::{Command, ProjectId};
use welcome::Event;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::arrival::Arrival;

impl PhoneView {
    pub(crate) fn tell_the_arrival(
        &self,
        answer: &Answer,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(arrival) = &self.arrival {
            arrival
                .view
                .update(cx, |view, cx| view.answer(answer, window, cx));
        }
    }

    pub(super) fn hear_arrival(
        &mut self,
        event: &Event,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            Event::Show(request) => self.ports.voice.say(request),
            Event::Keyboard(kind) => self.ports.voice.choose_keyboard(*kind),
            Event::Paired { host, client } => {
                self.adopt(host, client);
                self.follow(window, cx);
            },
            Event::Open { host, space } => self.land((host, space), window, cx),
            Event::Entered => self.lay_the_arrival(window, cx),
            Event::Closed => self.close_the_arrival(window, cx),
        }
    }

    fn adopt(
        &self,
        host: &HostId,
        client: &str,
    ) {
        if let Err(error) = self.ports.hosts.adopt(host, client) {
            tracing::error!(%error, "a paired host is not followed");
            self.ports.fail(&error.to_string());
        }
    }

    fn land(
        &mut self,
        (host, space): (&HostId, &str),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.stage.read(cx).stage().shows_strip() {
            return self.enter((host, space), window, cx);
        }
        if let Some(arrival) = &mut self.arrival {
            arrival.lands_in = Some((host.clone(), space.to_owned()));
        }
        let id = format!("host-{host}");
        Self::with_place_of(id, window, cx, |view, slot, _, cx| {
            let arrival = view.arrival.as_ref();
            let set = |arrival: &Arrival| arrival.land_on(slot, cx);
            arrival.map_or_default(set);
        });
    }

    fn close_the_arrival(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let arrival = self.arrival.take();
        self.lay_the_cover(cx);
        if let Some((host, space)) = arrival.and_then(|arrival| arrival.lands_in) {
            self.enter((&host, &space), window, cx);
        }
        self.follow(window, cx);
    }

    fn enter(
        &mut self,
        (host, space): (&HostId, &str),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let space = ProjectId::from(space);
        self.ports.ask(Command::SelectHost(host.as_str().into()));
        self.ports.ask(Command::SelectProject(space.clone()));
        self.follow(window, cx);
        self.threads
            .update(cx, |threads, cx| threads.open_path((space, Vec::new()), cx));
        self.stage
            .update(cx, |stage, cx| stage.open_level(0, window, cx));
        self.leave_the_thread(window, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{App, TestAppContext, px};
    use platform::KeyboardKind;
    use stage::Page;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const SEARCH: &str = r#"{"kind":"shortcut","id":"search"}"#;

    fn devbox() -> HostId {
        HostId::new("devbox").unwrap()
    }

    fn arrive(
        opened: &mut Opened,
        event: Event,
    ) {
        let view = opened.ear.view.clone();
        view.update(&mut opened.window, |view, cx| {
            let arrival = view.arrival.as_ref().expect("the welcome");
            arrival.view.update(cx, |_, cx| cx.emit(event));
        });
        opened.window.run_until_parked();
    }

    fn land(opened: &mut Opened) {
        arrive(
            opened,
            Event::Open {
                host: devbox(),
                space: "site".to_owned(),
            },
        );
    }

    fn is_in_the_new_space(opened: &Opened) -> bool {
        let entered = Command::SelectProject("site".into());
        opened.route().host() == Some("devbox") && opened.asked(&entered)
    }

    #[gpui::test]
    fn the_first_host_is_kept_and_opens_in_the_picked_space(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.unpair();
        arrive(
            &mut opened,
            Event::Paired {
                host: devbox(),
                client: "c1".to_owned(),
            },
        );
        assert_eq!(opened.adopted(), [("devbox".to_owned(), "c1".to_owned())]);
        assert!(
            opened.window.debug_bounds("cover").is_some(),
            "a space is picked first"
        );
        land(&mut opened);
        assert!(
            is_in_the_new_space(&opened),
            "it is there while the lens lands"
        );
        arrive(&mut opened, Event::Closed);
        assert!(opened.window.debug_bounds("cover").is_none());
        assert_eq!(opened.standing(), (Page::Threads, 0));
    }

    #[gpui::test]
    fn a_field_of_the_welcome_has_its_keyboard_and_the_search_after_it_the_plain_one(
        cx: &mut TestAppContext
    ) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.open_the_hosts();
        opened.press_part("rail-add-host");
        opened.press_part("type");
        assert_eq!(opened.keyboards(), [KeyboardKind::Address]);
        opened.tell(SEARCH);
        assert_eq!(opened.keyboards(), [KeyboardKind::Address], "it is covered");
        opened.press_part("back");
        opened.press_part("back");
        assert!(opened.window.debug_bounds("cover").is_none());
        opened.tell(SEARCH);
        opened.settle();
        let is_typed = |window: &mut Window, cx: &mut App| window.focused(cx).is_some();
        assert!(opened.window.update(is_typed), "the search is open");
        let given_back = [KeyboardKind::Address, KeyboardKind::Plain];
        assert_eq!(opened.keyboards(), given_back);
    }

    #[gpui::test]
    fn a_host_added_from_the_strip_lands_there_before_its_space_opens(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(1210.0)));
        opened.open_the_hosts();
        opened.press_part("rail-add-host");
        land(&mut opened);
        assert!(
            !is_in_the_new_space(&opened),
            "the strip stays while it lands"
        );
        arrive(&mut opened, Event::Closed);
        opened.settle();
        assert!(is_in_the_new_space(&opened));
        assert!(opened.window.debug_bounds("rail").is_none());
        assert_eq!(opened.standing(), (Page::Threads, 0));
    }
}
