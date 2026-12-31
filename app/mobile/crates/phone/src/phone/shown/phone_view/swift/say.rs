use gpui::{AnyElement, App, Context, IntoElement as _, Styled as _, Window, canvas};
use sheet::Request;
use stage::Page;
use ui::Theme;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::heard::key_command::KeyCommand;
use crate::phone::swift::said::capsule::capsule;
use crate::phone::swift::said::look::look;
use crate::phone::swift::said::new_thread::new_thread;

impl PhoneView {
    pub(crate) fn say_new_thread(
        &mut self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) {
        let button = self.new_thread_button(window, cx);
        if self.button.as_ref() == Some(&button) {
            return;
        }
        self.ports.voice.say(&button);
        self.button = Some(button);
    }

    pub(crate) fn when_all_stands(cx: &Context<'_, Self>) -> AnyElement {
        let view = cx.entity();
        let say = move |_, window: &mut Window, cx: &mut App| {
            view.update(cx, |view, cx| view.say_what_lies_over_pages(window, cx));
        };
        let last = canvas(say, |_, (), _, _| {});
        last.absolute().size_0().into_any_element()
    }

    fn say_what_lies_over_pages(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        self.say_header_buttons(window, cx);
        self.say_capsule(window, cx);
        self.say_notes(window, cx);
    }

    fn say_header_buttons(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        let buttons = self.stage.read(cx).header_buttons(window, cx);
        let glass = Request::HeaderButtons { buttons };
        if self.over.glass.as_ref() == Some(&glass) {
            return;
        }
        self.ports.voice.say(&glass);
        self.over.glass = Some(glass);
    }

    fn say_capsule(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        let capsule = self.capsule_over_the_list(window, cx);
        if self.over.capsule == capsule {
            return;
        }
        let said = capsule.as_ref().unwrap_or(&Request::HideCapsule);
        self.ports.voice.say(said);
        self.over.capsule = capsule;
    }

    fn capsule_over_the_list(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<Request> {
        let outage = self.outage.as_ref()?;
        let link = outage.link()?;
        let is_searched = self.threads.read(cx).is_searched();
        let column = self.stage.read(cx).column(Page::Threads, window, cx);
        let column = column.filter(|_| !is_searched)?;
        Some(capsule((link, outage.name()), column))
    }

    pub(crate) fn say_shortcuts(
        &mut self,
        cx: &App,
    ) {
        let keymap = self.ports.hosts.keymap();
        let new_thread = self.ports.places.active_project();
        let new_thread = new_thread.filter(|_| !self.is_covered());
        let new_thread = new_thread.map(|_| KeyCommand::NewThread);
        let close_tab = self.tab_to_close(cx).filter(|_| !self.is_covered());
        let close_tab = close_tab.map(|_| KeyCommand::CloseTab);
        let everywhere = [KeyCommand::Settings, KeyCommand::Search];
        let everywhere = everywhere.into_iter().filter(|_| !self.is_covered());
        let commands = new_thread.into_iter().chain(close_tab).chain(everywhere);
        let terminal = self.work.desk.read(cx).shortcuts().into_iter();
        let terminal = terminal.filter(|_| !self.is_covered());
        let commands = commands.filter_map(|command| command.shortcut(&keymap));
        let items = commands.chain(terminal).collect();
        let shortcuts = Request::Shortcuts { items };
        if self.shortcuts.as_ref() == Some(&shortcuts) {
            return;
        }
        self.ports.voice.say(&shortcuts);
        self.shortcuts = Some(shortcuts);
    }

    pub(crate) fn say_the_ground(
        &mut self,
        cx: &App,
    ) {
        let arrival = self.arrival.as_ref();
        let ground =
            arrival.map_or_else(|| Theme::app(cx).appearance(), |arrival| arrival.ground(cx));
        if self.ground == Some(ground) {
            return;
        }
        self.ports.voice.put_the_bar_on(ground);
        self.ground = Some(ground);
    }

    pub(crate) fn say_look(
        &self,
        cx: &App,
    ) {
        self.ports.voice.say(&look(&Theme::app(cx)));
    }

    fn new_thread_button(
        &self,
        window: &Window,
        cx: &App,
    ) -> Request {
        let is_open = !self.is_covered();
        let is_known =
            is_open && self.chosen_host().is_some() && self.ports.places.active_project().is_some();
        if !is_known {
            return Request::HideNewThread;
        }
        let height = window.viewport_size().height.into();
        let below = (self.ports.safe_area)(window).bottom.into();
        new_thread(&self.stage.read(cx).scene(window, cx), (height, below))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sheet::{ElementState, Frame};
    use sidebar::DemoShell;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open, open_with};

    #[gpui::test]
    fn the_new_thread_button_follows_the_list(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        assert_eq!(opened.button_at(), Some(328.0));
        opened.open_the_hosts();
        assert_eq!(opened.button_at(), Some(416.0), "it moves with its page");
        opened.press("shut-strip");
        opened.hear_outcome("chat");
        opened.wait(Duration::from_secs(5));
        assert_eq!(opened.button_at(), None);
    }

    fn glass(opened: &Opened) -> Vec<(String, f32)> {
        let glass = opened.glass().into_iter();
        glass
            .map(|button| (button.face.id, button.frame.x))
            .collect()
    }

    #[gpui::test]
    fn the_header_buttons_are_told_with_the_frame_they_belong_to(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        assert_eq!(glass(&opened), [("hosts".to_owned(), 12.0)]);
        let said = opened.spoken.count();
        opened.settle();
        assert_eq!(opened.spoken.count(), said, "nothing has changed");
        opened.press("hosts");
        assert_eq!(glass(&opened), [("hosts".to_owned(), 100.0)]);
        opened.press("hosts");
        assert_eq!(glass(&opened), [("hosts".to_owned(), 12.0)]);
        opened.press_part("row inv demo");
        assert_eq!(glass(&opened), [("back".to_owned(), 12.0)]);
        opened.press_part("back");
        assert_eq!(glass(&opened), [("hosts".to_owned(), 12.0)]);
    }

    fn on_a_lost_computer(
        cx: &mut TestAppContext,
        (route, width): (Route, f32),
    ) -> Opened {
        let demo = DemoShell::on_down_host();
        let mut opened = open_with(cx, (route, px(width)), demo);
        opened.wait(Duration::from_millis(500));
        opened
    }

    fn left_and_seen(opened: &Opened) -> Option<(f32, f32)> {
        let capsule = opened.capsule()?;
        Some((capsule.frame.x, capsule.clip.x + capsule.clip.width))
    }

    #[gpui::test]
    fn the_capsule_goes_along_with_the_list(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (Route::default(), 402.0));
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
        opened.open_the_hosts();
        assert_eq!(left_and_seen(&opened), Some((109.0, 402.0)));
        opened.press("shut-strip");
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
    }

    fn in_a_thread() -> Route {
        let mut route = Route::default();
        route.enter_host("devbox");
        route.open_thread(("inv", "chat"));
        route
    }

    #[gpui::test]
    fn the_capsule_is_uncovered_by_the_thread_that_slides_away(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (in_a_thread(), 402.0));
        assert_eq!(left_and_seen(&opened), None);
        assert_eq!(opened.announced().len(), 1, "but it is heard");
        opened.tell(r#"{"kind":"pressHeaderButton","id":"back-thread"}"#);
        opened.wait(Duration::from_millis(120));
        let (_, seen) = left_and_seen(&opened).expect("a part of the list is seen");
        assert!(seen > 0.0 && seen < 402.0, "{seen}");
        opened.settle();
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
        assert_eq!(opened.announced().len(), 1);
    }

    #[gpui::test]
    fn on_the_ipad_the_capsule_stands_over_the_column_of_the_list(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (in_a_thread(), 1210.0));
        let list = opened.window.debug_bounds("page-threads").unwrap();
        let frame = opened.capsule().unwrap().frame;
        let middle = frame.x + frame.width / 2.0;
        assert_eq!(px(middle), list.center().x);
        assert!(px(frame.x + frame.width) < list.right());
    }

    #[gpui::test]
    fn the_capsule_makes_way_for_the_search(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (Route::default(), 402.0));
        opened.tell(r#"{"kind":"shortcut","id":"search"}"#);
        opened.settle();
        assert_eq!(opened.capsule(), None);
        opened.press_part("search-end");
        opened.settle();
        assert!(opened.capsule().is_some());
        assert_eq!(opened.announced().len(), 1, "it is said once");
    }

    fn rooms(
        opened: &mut Opened,
        stand: &[(String, Frame)],
    ) -> Vec<(String, Frame)> {
        let ids = stand.iter().map(|(id, _)| id.clone());
        let rooms = ids.map(|id| {
            let room = opened.part(&id);
            let place = (room.left().into(), room.top().into());
            (id, Frame::square(place, room.size.width.into()))
        });
        rooms.collect()
    }

    #[gpui::test]
    fn the_words_of_a_header_leave_room_where_its_buttons_stand(cx: &mut TestAppContext) {
        let mut thread = Route::default();
        thread.enter_host("local");
        thread.open_thread(("inv", "chat"));
        for (route, width, count) in [
            (Route::default(), 402.0, 1),
            (thread.clone(), 402.0, 2),
            (thread, 1210.0, 2),
        ] {
            let mut opened = open(cx, (route, px(width)));
            let glass = opened.glass().into_iter();
            let stand: Vec<_> = glass.map(|button| (button.face.id, button.frame)).collect();
            assert_eq!(stand.len(), count);
            assert_eq!(rooms(&mut opened, &stand), stand);
        }
    }

    #[gpui::test]
    fn the_way_back_lights_up_in_the_frame_that_takes_the_row(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.press_part("row inv demo");
        let row = opened.ids_of("row inv").remove(0);
        let (from, back) = (opened.part(&row).center(), opened.part("back").center());
        for (at, phase, states) in [
            (from, "began", &[][..]),
            (back, "moved", &[ElementState::Selected]),
        ] {
            let (x, y) = (f32::from(at.x), f32::from(at.y));
            opened.tell(&format!(
                r#"{{"kind":"carry","row":"{row}","at":{{"x":{x},"y":{y}}},"phase":"{phase}"}}"#
            ));
            assert_eq!(opened.glass()[0].face.states, states, "{phase}");
        }
    }

    #[gpui::test]
    fn without_a_space_there_is_nothing_to_start(cx: &mut TestAppContext) {
        let opened = open_with(
            cx,
            (Route::default(), px(402.0)),
            DemoShell::on_empty_host(),
        );
        assert_eq!(opened.button_at(), None);
        assert_eq!(opened.shortcuts(), ["settings", "search"]);
    }

    #[gpui::test]
    fn control_and_a_letter_are_the_terminals_while_it_is_typed_in(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        opened.window.update(|window, _| window.activate_window());
        opened.press("open-code-thread");
        opened.settle();
        opened.press_part("open terminal");
        opened.settle();
        opened.press_part("terminal");
        opened.settle();
        assert!(opened.shortcuts().contains(&"control-c".to_owned()));
        opened.at_the_desk(|desk, cx| desk.open_file("main.rs", cx));
        opened.settle();
        assert!(!opened.shortcuts().contains(&"control-c".to_owned()));
    }

    #[gpui::test]
    fn a_key_is_offered_while_it_has_something_to_do(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        assert_eq!(opened.shortcuts(), ["new-thread", "settings", "search"]);
        opened.at_the_desk(|desk, cx| desk.open_file("main.rs", cx));
        assert_eq!(
            opened.shortcuts(),
            ["new-thread", "close-tab", "settings", "search"]
        );
        assert_eq!(opened.keys(), ["n", "w", ",", "k"]);
        opened.choose(Some("mod+shift+y"), None);
        assert_eq!(opened.keys(), ["y", "w", ",", "k"]);
        opened.tell(r#"{"kind":"shortcut","id":"close-tab"}"#);
        opened.settle();
        assert_eq!(opened.tabs(), 0);
        assert_eq!(opened.shortcuts(), ["new-thread", "settings", "search"]);
    }
}
