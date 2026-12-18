use gpui::{App, Context, Focusable as _, Window};

use crate::column::overview::Overview;
use crate::column::overview::space::opening::Opener;
use crate::column::overview::space::opening::borrowed::Borrowed;
use crate::sidebar::{Event, Sidebar};

impl Overview {
    pub(in crate::column::overview) fn want_keyboard_again(
        &mut self,
        cx: &App,
    ) {
        let query = self.search.query();
        self.claim = query.map(|query| query.focus_handle(cx));
    }

    pub(in crate::column::overview) fn forget_lost_keyboard(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        if self.holds_keyboard(window, cx) {
            return;
        }
        self.borrowed = None;
        self.want_keyboard_again(cx);
    }

    pub(super) fn keyboard_due_back(
        &mut self,
        window: &Window,
        cx: &App,
    ) -> Option<Borrowed> {
        if self.is_open() {
            return None;
        }
        let borrowed = self.borrowed.take()?;
        self.holds_keyboard(window, cx).then_some(borrowed)
    }

    fn holds_keyboard(
        &self,
        window: &Window,
        cx: &App,
    ) -> bool {
        let query = self.search.query();
        let typing = query.is_some_and(|query| query.focus_handle(cx).is_focused(window));
        typing || self.focus.contains_focused(window, cx)
    }
}

impl Sidebar {
    pub(crate) fn open_by_press(
        &mut self,
        opener: Opener,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.is_overview_open() {
            return;
        }
        cx.emit(Event::PressedOpen);
        self.open_overview_from(opener, window, cx);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{Entity, VisualTestContext};

    use crate::sidebar::{Event, Sidebar};
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    fn heard(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> Rc<RefCell<Vec<Event>>> {
        let events = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&events);
        let record = move |_, event: &Event, _: &mut gpui::App| {
            sink.borrow_mut().push(event.clone());
        };
        cx.update(|_, cx| cx.subscribe(sidebar, record).detach());
        events
    }

    #[gpui::test]
    fn the_view_says_when_it_takes_the_keyboard_and_when_it_gives_it_back(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let events = heard(&sidebar, cx);
        press(cx, "space-button");
        press(cx, "space-button");
        let wanted = [
            Event::PressedOpen,
            Event::KeyboardTaken,
            Event::KeyboardReturned,
        ];
        assert_eq!(events.take(), wanted);
        sidebar.update_in(cx, Sidebar::search);
        sidebar.update_in(cx, Sidebar::search);
        assert_eq!(events.take(), [Event::KeyboardTaken], "taken once");
    }
}
