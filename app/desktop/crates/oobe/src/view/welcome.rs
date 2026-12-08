use std::time::Instant;

use gpui::{Context, Div, IntoElement, ParentElement as _, Pixels, Styled as _, Window, div, px};
use ui::{StageAction, Theme, Wordmark};

use super::View;
use crate::look::{HEADING_LINES, WELCOME_LABEL, mark_color};
use crate::view::letter_pose::{BUTTON_ORDER, LetterPose, button_pose, mark_pose};
use crate::view::letter_rise::LetterRise;
use crate::view::step_motion::StepMotion;

const GAP: Pixels = px(30.0);
const MARK_WIDTH: Pixels = px(132.0);
const HEADING_SIZE: Pixels = px(64.0);
const HEADING_LINE: Pixels = px(69.12);

fn heading(
    family: &'static str,
    clock: (StepMotion, Instant),
) -> Div {
    let [first, second] = HEADING_LINES;
    div()
        .flex()
        .flex_col()
        .items_center()
        .font_family(family)
        .text_size(HEADING_SIZE)
        .line_height(HEADING_LINE)
        .child(LetterRise::new(first, 0, clock))
        .child(LetterRise::new(second, first.len(), clock))
}

fn posed(
    content: impl IntoElement,
    pose: LetterPose,
) -> Div {
    div()
        .relative()
        .top(px(pose.offset_y))
        .opacity(pose.alpha)
        .child(content)
}

impl View {
    pub(super) fn welcome(
        &self,
        now: Instant,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let me = cx.entity();
        let start = StageAction::primary("oobe-start", WELCOME_LABEL)
            .on_press(move |_, cx| me.update(cx, View::advance));
        let theme = Theme::of(window, cx);
        let mark = Wordmark::new(MARK_WIDTH).color(mark_color(theme.appearance()));
        let motion = self.motion;
        div()
            .flex()
            .flex_col()
            .items_center()
            .gap(GAP)
            .child(posed(mark, motion.welcome((0, mark_pose), now)))
            .child(heading(theme.heading_family(), (motion, now)))
            .child(posed(
                start,
                motion.welcome((BUTTON_ORDER, button_pose), now),
            ))
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;

    use crate::screen::Screen;
    use crate::test_support::FakeCheck;
    use crate::view::tests::{open, press, screen_of};

    #[gpui::test]
    fn the_welcome_button_leads_to_the_system_check(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open(cx, Screen::Welcome, &check);
        press(cx, "oobe-start");
        assert_eq!(screen_of(&view, cx), Screen::SystemCheck);
        assert_eq!(cx.debug_bounds("stage-back"), None, "no way back");
    }
}
