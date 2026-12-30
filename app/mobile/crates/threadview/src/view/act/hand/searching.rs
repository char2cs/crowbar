use std::rc::Rc;

use gpui::{Context, Entity, Window};
use sheet::Request;
use stage::Search;
use ui::{TextInput, TextInputEvent};

use crate::page::search::finding::{matching, recent};
use crate::view::View;
use crate::view::act::watch::movement;

impl View {
    pub(crate) fn typed(
        &mut self,
        _: Entity<TextInput>,
        event: &TextInputEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            TextInputEvent::Changed(_) => {
                self.finder.scroll.set_offset(gpui::Point::default());
                self.look_again(cx);
                cx.notify();
            },
            TextInputEvent::Submitted => Self::ask(Request::HideKeyboard, cx),
            TextInputEvent::Cancelled => self.shut_search(cx),
            _ => {},
        }
    }

    pub(crate) fn look_again(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.finder.is_open() {
            return;
        }
        self.look(cx);
    }

    pub(crate) fn look(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(host) = self.shelf.computer().host() else {
            return;
        };
        let spaces = self.shelf.data().search_spaces();
        let query = self.finder.field.read(cx).text().trim().to_owned();
        let active = self.shelf.active().map(|space| &space.id);
        let found = match query.as_str() {
            "" => recent(&spaces, (&host.id, active)),
            query => matching(&spaces, &host.id, query),
        };
        self.finder.found = Rc::new(found);
    }

    pub(crate) fn search_settled(
        &mut self,
        was: Search,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match (was, self.list().search) {
            (Search::Shut, Search::Open) => self.search_opened(window, cx),
            (Search::Open, Search::Shut) => self.search_shut(cx),
            _ => {},
        }
    }

    fn search_opened(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.look(cx);
        let field = self.finder.field.clone();
        field.update(cx, |field, cx| field.focus(window, cx));
        cx.notify();
    }

    pub(crate) fn clear_or_shut(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.finder.field.read(cx).text().is_empty() {
            return self.shut_search(cx);
        }
        self.empty_field(cx);
        self.look(cx);
        cx.notify();
    }

    pub(crate) fn shut_search(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.finder.slide.go(0.0, self.clock.now(), movement(cx));
        self.search_shut(cx);
    }

    fn search_shut(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.empty_field(cx);
        Self::ask(Request::HideKeyboard, cx);
        cx.notify();
    }

    fn empty_field(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let field = self.finder.field.clone();
        field.update(cx, |field, cx| field.set_text("", cx));
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};
    use sidebar::{HostId, ProjectId, RowId};
    use stage::{Gesture, Search};

    use super::*;
    use crate::test_support::rows::{home, thread};
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};
    use crate::view::event::Event;

    fn pulled(cx: &mut TestAppContext) -> Screen<'_> {
        let far = vec![thread("deploy", 0, "Deploy the map")];
        let spaces = vec![
            (project("here", "home"), home()),
            (project("box", "work"), far),
        ];
        let mut screen = Screen::open(cx, Shell::new(spaces));
        screen.pull_search();
        screen
    }

    fn search_of(screen: &mut Screen<'_>) -> Search {
        screen.view.update(screen.cx, |view, _| view.list().search)
    }

    #[gpui::test]
    fn a_pull_opens_it_and_words_find_threads_on_two_hosts(cx: &mut TestAppContext) {
        let mut screen = pulled(cx);
        assert_eq!(search_of(&mut screen), Search::Open);
        assert_eq!(screen.element("search-note").label, "Recent");
        screen.cx.simulate_input("map");
        screen.draw();
        assert_eq!(screen.ids("found"), ["home map", "work deploy"]);
        let place = screen.element("found home map").value;
        assert_eq!(place.as_deref(), Some("home/Ideas"));
        screen.press("found work deploy");
        assert_eq!(*screen.shell.shown.borrow(), HostId::from("box"));
        let opened = Event::OpenThread {
            space: ProjectId::from("work"),
            row: RowId::from("deploy"),
        };
        assert_eq!(screen.told.borrow().last(), Some(&opened));
        assert_eq!(search_of(&mut screen), Search::Shut);
    }

    #[gpui::test]
    fn nothing_found_is_said_and_the_field_is_cleared_then_shut(cx: &mut TestAppContext) {
        let mut screen = pulled(cx);
        screen.cx.simulate_input("zebra");
        screen.draw();
        let note = screen.element("search-note").label;
        assert_eq!(note, "No thread matches “zebra”.");
        screen.press("search-end");
        assert_eq!(screen.element("search-note").label, "Recent");
        screen.press("search-end");
        assert_eq!(search_of(&mut screen), Search::Shut);
    }

    #[gpui::test]
    fn a_return_is_done_and_a_push_up_shuts_it(cx: &mut TestAppContext) {
        let mut screen = pulled(cx);
        screen.told.borrow_mut().clear();
        screen.cx.simulate_keystrokes("enter");
        assert_eq!(screen.asked(), Some(Request::HideKeyboard));
        assert_eq!(search_of(&mut screen), Search::Open);
        screen.swipe(Gesture::Search, point(px(0.0), px(-180.0)));
        assert_eq!(search_of(&mut screen), Search::Shut);
    }
}
