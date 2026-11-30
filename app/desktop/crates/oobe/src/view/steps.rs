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
        if self.is_held() || self.motion.is_leaving() {
            return;
        }
        self.failure = None;
        if self.screen == Screen::PickColors {
            return self.create(cx);
        }
        self.turn_to(self.screen.next(), cx);
    }

    pub(super) fn back(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.motion.is_leaving() {
            return;
        }
        self.failure = None;
        self.turn_to(self.screen.previous(), cx);
    }

    fn is_held(&self) -> bool {
        match self.screen {
            Screen::SystemCheck => !self.git_ready(),
            Screen::AddSpace => self.folder.is_none(),
            Screen::Welcome | Screen::PickColors => false,
        }
    }

    fn turn_to(
        &mut self,
        to: Screen,
        cx: &mut Context<'_, Self>,
    ) {
        let since = cx.background_executor().now();
        self.motion = StepMotion::Leaving {
            since,
            from: self.screen,
            to,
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
        if self.motion.needs_frames() {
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
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.addable() {
            return;
        }
        self.requested.clone_from(&self.folder);
        cx.emit(Event::CreateSpace);
        cx.notify();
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
        press(cx, "oobe-continue");
        press(cx, "stage-back");
        assert_eq!(screen_of(&view, cx), Screen::AddSpace, "from the colours");
    }
}
