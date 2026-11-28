use std::time::Instant;

use gpui::{Context, Div, ParentElement as _, Styled as _, Window, div};
use ui::{Motion, StagePanel};

use super::View;
use crate::event::Event;
use crate::screen::Screen;
use crate::view::step_motion::StepMotion;

impl View {
    pub(super) fn advance(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let blocked = self.screen == Screen::SystemCheck && !self.git_ready();
        if blocked || self.motion.is_leaving() {
            return;
        }
        if self.screen == Screen::AddSpace {
            return self.create(cx);
        }
        self.leave(cx);
    }

    pub(super) fn back(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.motion.is_leaving() {
            self.leave(cx);
        }
    }

    fn leave(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let since = cx.background_executor().now();
        self.motion = StepMotion::Leaving {
            since,
            from: self.screen,
        };
        cx.notify();
    }

    pub(super) fn ask_folder(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.motion.is_leaving() {
            cx.emit(Event::ChooseFolder);
        }
    }

    pub(super) fn tick(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Instant {
        let now = cx.background_executor().now();
        (self.motion, self.screen) = self.motion.advance(self.screen, (now, Motion::of(cx)));
        if self.motion != StepMotion::Still {
            window.request_animation_frame();
        }
        now
    }

    pub(super) fn posed(
        &self,
        panel: StagePanel,
        now: Instant,
    ) -> Div {
        let motion = self.motion;
        let panel = panel
            .header_poses(move |index| motion.header(index, now))
            .body_alpha(motion.body_alpha(now));
        div().opacity(motion.panel_alpha(now)).child(panel)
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
