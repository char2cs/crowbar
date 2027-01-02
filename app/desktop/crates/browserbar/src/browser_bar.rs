use gpui::{AppContext as _, Context, Entity, EventEmitter, Focusable as _, Subscription, Window};
use ui::{Surface, TextInput, TextInputEvent};

use crate::bar_form::BarForm;
use crate::event::Event;
use crate::progress::Progress;

const PLACEHOLDER: &str = "Search or enter address";
const BLANK_PAGE: &str = "about:blank";

pub struct BrowserBar {
    pub(crate) input: Entity<TextInput>,
    pub(crate) picking: bool,
    pub(crate) address: String,
    in_use: bool,
    pub(crate) progress: Progress,
    pub(crate) form: BarForm,
    _input_events: Subscription,
}

impl std::fmt::Debug for BrowserBar {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("BrowserBar").finish_non_exhaustive()
    }
}

impl EventEmitter<Event> for BrowserBar {}

impl BrowserBar {
    pub fn new(cx: &mut Context<'_, Self>) -> Self {
        Self::shaped(BarForm::Pointer, cx)
    }

    pub fn for_touch(cx: &mut Context<'_, Self>) -> Self {
        Self::shaped(BarForm::Touch, cx)
    }

    fn shaped(
        form: BarForm,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let input = cx.new(|cx| {
            TextInput::new(PLACEHOLDER, cx)
                .on(Surface::Window)
                .style(form.field())
        });
        let subscription =
            cx.subscribe(&input, |bar: &mut Self, _, event, cx| bar.heard(event, cx));
        Self {
            input,
            picking: false,
            address: String::new(),
            in_use: false,
            progress: Progress::default(),
            form,
            _input_events: subscription,
        }
    }

    pub fn set_address(
        &mut self,
        address: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let address = match address {
            BLANK_PAGE => "",
            page => page,
        };
        address.clone_into(&mut self.address);
        cx.notify();
        if !self.in_use {
            self.show_page_address(cx);
        }
    }

    pub fn set_progress(
        &mut self,
        progress: Progress,
        cx: &mut Context<'_, Self>,
    ) {
        self.progress = progress;
        cx.notify();
    }

    #[must_use]
    pub const fn is_in_use(&self) -> bool {
        self.in_use
    }

    fn show_page_address(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        self.input
            .update(cx, |input, cx| input.set_text(&self.address, cx));
    }

    pub(crate) fn follow_field(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let in_use = self.input.focus_handle(cx).is_focused(window);
        if std::mem::replace(&mut self.in_use, in_use) && !in_use {
            self.show_page_address(cx);
        }
    }

    pub fn begin_pick(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.picking = true;
        cx.notify();
    }

    pub fn end_pick(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.picking = false;
        cx.notify();
    }

    fn heard(
        &mut self,
        event: &TextInputEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            TextInputEvent::Submitted => {
                self.input.read(cx).text().clone_into(&mut self.address);
                cx.emit(Event::Go(self.address.clone()));
            },
            TextInputEvent::Cancelled => cx.emit(Event::Leave),
            _ => {},
        }
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{TestAppContext, VisualTestContext, px};

    use super::*;

    const STEP: f32 = 6.0;
    const REACH: f32 = 1200.0;
    const BAND: f32 = 16.0;

    type Events = Rc<RefCell<Vec<Event>>>;

    fn open<'a>(
        address: &str,
        cx: &'a mut TestAppContext,
    ) -> (Entity<BrowserBar>, Events, &'a mut VisualTestContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let (bar, cx) = cx.add_window_view(|_, cx| BrowserBar::new(cx));
        let events: Events = Rc::default();
        let sink = Rc::clone(&events);
        let push = move |_, event: &Event, _: &mut gpui::App| sink.borrow_mut().push(event.clone());
        cx.update(|_, cx| cx.subscribe(&bar, push).detach());
        bar.update(cx, |bar, cx| bar.set_address(address, cx));
        cx.run_until_parked();
        (bar, events, cx)
    }

    fn click_everywhere(cx: &mut VisualTestContext) {
        let middle = f32::from(cx.update(|window, _| window.viewport_size().height)) / 2.0;
        let along = |from: f32, to: f32| {
            std::iter::successors(Some(from), |at| Some(at + STEP)).take_while(move |at| *at < to)
        };
        let rows = along(middle - BAND, middle + BAND);
        let grid = rows.flat_map(|y| along(0.0, REACH).map(move |x| (x, y)));
        for (x, y) in grid {
            cx.simulate_click(gpui::point(px(x), px(y)), gpui::Modifiers::none());
        }
    }

    #[gpui::test]
    fn enter_in_the_field_asks_to_go_to_what_was_typed(cx: &mut TestAppContext) {
        let (bar, events, cx) = open("example.com", cx);
        let input = bar.read_with(cx, |bar, _| bar.input.clone());
        cx.update(|window, cx| input.update(cx, |field, cx| field.focus(window, cx)));
        cx.simulate_keystrokes("enter");
        assert_eq!(*events.borrow(), vec![Event::Go("example.com".to_owned())]);
    }

    #[gpui::test]
    fn an_address_the_page_goes_to_waits_until_the_user_leaves_the_field(cx: &mut TestAppContext) {
        let (bar, _, cx) = open("a.test", cx);
        let input = bar.read_with(cx, |bar, _| bar.input.clone());
        let shown = |cx: &mut VisualTestContext| {
            bar.read_with(cx, |bar, cx| bar.input.read(cx).text().to_owned())
        };
        cx.update(|window, cx| input.update(cx, |field, cx| field.focus(window, cx)));
        cx.simulate_input("/half");
        let typed = shown(cx);
        bar.update(cx, |bar, cx| bar.set_address("b.test", cx));
        cx.run_until_parked();
        assert_eq!(shown(cx), typed, "still typing");
        cx.simulate_input("way");
        assert_eq!(shown(cx), format!("{typed}way"), "at the same caret");
        cx.update(Window::blur);
        cx.run_until_parked();
        assert_eq!(shown(cx), "b.test");
        bar.update(cx, |bar, cx| bar.set_address("c.test", cx));
        assert_eq!(shown(cx), "c.test", "nobody is typing");
    }

    #[gpui::test]
    fn with_no_page_or_the_blank_page_no_button_asks_for_anything(cx: &mut TestAppContext) {
        let (bar, events, cx) = open("about:blank", cx);
        let shown = bar.read_with(cx, |bar, cx| bar.input.read(cx).text().to_owned());
        assert_eq!(shown, "", "the field shows its placeholder");
        click_everywhere(cx);
        bar.update(cx, |bar, cx| bar.set_address("", cx));
        click_everywhere(cx);
        assert_eq!(
            *events.borrow(),
            Vec::new(),
            "back, forward, reload and pick are disabled"
        );
    }

    #[gpui::test]
    fn every_button_asks_for_its_own_event(cx: &mut TestAppContext) {
        let (_, events, cx) = open("example.com", cx);
        click_everywhere(cx);
        let seen = events.borrow();
        for expected in [
            Event::Back,
            Event::Forward,
            Event::Reload,
            Event::TogglePick,
        ] {
            assert!(seen.contains(&expected), "{expected:?} in {seen:?}");
        }
    }

    #[gpui::test]
    fn a_finger_gets_the_same_buttons_without_the_pick(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let (bar, cx) = cx.add_window_view(|_, cx| BrowserBar::for_touch(cx));
        let events: Events = Rc::default();
        let sink = Rc::clone(&events);
        let push = move |_, event: &Event, _: &mut gpui::App| sink.borrow_mut().push(event.clone());
        cx.update(|_, cx| cx.subscribe(&bar, push).detach());
        bar.update(cx, |bar, cx| bar.set_address("example.com", cx));
        click_everywhere(cx);
        let seen = events.borrow();
        for expected in [Event::Back, Event::Forward, Event::Reload] {
            assert!(seen.contains(&expected), "{expected:?} in {seen:?}");
        }
        assert!(!seen.contains(&Event::TogglePick), "{seen:?}");
    }
}
