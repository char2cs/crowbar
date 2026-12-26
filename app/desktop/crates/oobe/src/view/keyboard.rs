use gpui::{Context, FocusHandle, KeyDownEvent, Window};

use super::View;
use crate::view::screen::Screen;

impl View {
    pub(super) fn keyboard(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> FocusHandle {
        if let Some(focus) = &self.focus {
            return focus.clone();
        }
        let focus = cx.focus_handle();
        window.focus(&focus, cx);
        self.focus = Some(focus.clone());
        focus
    }

    pub(super) fn take_keyboard(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(focus) = &self.focus {
            window.focus(focus, cx);
        }
    }

    pub(super) fn key_pressed(
        &mut self,
        event: &KeyDownEvent,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if event.is_held {
            return;
        }
        match event.keystroke.key.as_str() {
            "enter" => self.confirm(cx),
            "escape" if self.screen == Screen::PickColors => self.back(cx),
            _ => return,
        }
        cx.stop_propagation();
    }

    fn confirm(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.screen == Screen::AddSpace && self.folder.is_none() {
            return self.ask_folder(cx);
        }
        self.advance(cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{KeyDownEvent, Keystroke, TestAppContext};

    use crate::event::Event;
    use crate::view::screen::Screen;
    use crate::view::tests::{choose, click, events, open, screen_of, settle};

    #[gpui::test]
    fn the_keyboard_walks_the_first_run(cx: &mut TestAppContext) {
        let (view, cx) = open(cx, Screen::Welcome);
        let seen = events(&view, cx);
        cx.simulate_keystrokes("enter");
        settle(cx);
        assert_eq!(screen_of(&view, cx), Screen::AddSpace);
        cx.simulate_keystrokes("enter");
        assert_eq!(seen.borrow().as_slice(), [Event::ChooseFolder]);
        choose(&view, cx);
        cx.simulate_keystrokes("enter");
        settle(cx);
        assert_eq!(screen_of(&view, cx), Screen::PickColors);
        cx.simulate_keystrokes("escape");
        settle(cx);
        assert_eq!(screen_of(&view, cx), Screen::AddSpace);
    }

    #[gpui::test]
    fn the_keyboard_stays_with_first_run_after_the_colours_are_left(cx: &mut TestAppContext) {
        let (view, cx) = open(cx, Screen::AddSpace);
        choose(&view, cx);
        cx.simulate_keystrokes("enter");
        settle(cx);
        click(cx, "oobe-colors");
        cx.simulate_keystrokes("escape");
        settle(cx);
        cx.simulate_keystrokes("enter");
        settle(cx);
        assert_eq!(screen_of(&view, cx), Screen::PickColors);
    }

    #[gpui::test]
    fn a_held_key_does_not_ask_again(cx: &mut TestAppContext) {
        let (view, cx) = open(cx, Screen::AddSpace);
        let seen = events(&view, cx);
        cx.simulate_event(KeyDownEvent {
            keystroke: Keystroke::parse("enter").expect("a key"),
            is_held: true,
            prefer_character_input: false,
        });
        assert_eq!(seen.borrow().as_slice(), []);
    }
}
