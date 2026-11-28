use gpui::Context;

use super::View;
use crate::event::Event;
use crate::screen::Screen;

impl View {
    pub(super) fn advance(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.screen == Screen::SystemCheck && !self.git_ready() {
            return;
        }
        if self.screen == Screen::AddSpace {
            return self.create(cx);
        }
        self.screen = self.screen.next();
        cx.notify();
    }

    pub(super) fn back(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.screen = Screen::SystemCheck;
        cx.notify();
    }

    pub(super) fn addable(&self) -> bool {
        let folder = self.folder.as_ref();
        folder.is_some_and(|folder| !(self.adding)(&folder.path))
    }

    fn create(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.addable() {
            cx.emit(Event::CreateSpace);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use store::{Tool, ToolReport};

    use super::*;
    use crate::test_support::FakeCheck;
    use crate::view::tests::{choose, open, press, screen_of};

    #[gpui::test]
    fn back_returns_to_the_system_check_and_keeps_the_folder(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let installed = ToolReport {
            installed: true,
            ..ToolReport::default()
        };
        check.answer(Tool::Git, installed);
        let (view, cx) = open(cx, Screen::AddSpace, &check);
        choose(&view, cx);
        press(cx, "stage-back");
        assert_eq!(screen_of(&view, cx), Screen::SystemCheck);
        press(cx, "oobe-continue");
        assert_eq!(screen_of(&view, cx), Screen::AddSpace);
        assert!(cx.debug_bounds("oobe-chosen").is_some(), "still chosen");
    }
}
