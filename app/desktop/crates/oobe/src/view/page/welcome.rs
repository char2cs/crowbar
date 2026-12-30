use std::time::Instant;

use gpui::{Context, Div, IntoElement, ParentElement as _, Pixels, Styled as _, Window, div, px};
use ui::{LetterPose, LetterRise, StageAction, Theme, Wordmark};

use crate::look::{HEADING_LINES, WELCOME_LABEL};
use crate::view::View;
use crate::view::motion::letter_pose::{BUTTON_ORDER, button_pose};
use crate::view::motion::step_motion::StepMotion;

const GAP: Pixels = px(30.0);
const MARK_WIDTH: Pixels = px(132.0);
const HEADING_SIZE: Pixels = px(64.0);
const HEADING_TRACKING: f32 = -0.01;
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
        .child(line(first, 0, clock))
        .child(line(second, first.len(), clock))
}

fn line(
    text: &'static str,
    first: usize,
    (motion, now): (StepMotion, Instant),
) -> LetterRise {
    LetterRise::new(text, HEADING_TRACKING, move |glyph| {
        let index = first + glyph;
        motion.welcome(
            (index + 1, |elapsed| LetterPose::letter(index, elapsed)),
            now,
        )
    })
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
    pub(in crate::view) fn welcome(
        &self,
        now: Instant,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let me = cx.entity();
        let start = StageAction::primary("oobe-start", WELCOME_LABEL)
            .on_press(move |_, cx| me.update(cx, View::advance));
        let theme = Theme::of(window, cx);
        let mark = Wordmark::new(MARK_WIDTH).color(Wordmark::moss(theme.appearance()));
        let motion = self.motion;
        div()
            .flex()
            .flex_col()
            .items_center()
            .gap(GAP)
            .child(posed(mark, motion.welcome((0, LetterPose::mark), now)))
            .child(heading(theme.heading_family(), (motion, now)))
            .child(posed(
                start,
                motion.welcome((BUTTON_ORDER, button_pose), now),
            ))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::view::screen::Screen;
    use crate::view::tests::{open, press, screen_of};

    #[gpui::test]
    fn the_welcome_button_leads_to_adding_a_space(cx: &mut TestAppContext) {
        let (view, cx) = open(cx, Screen::Welcome);
        press(cx, "oobe-start");
        assert_eq!(screen_of(&view, cx), Screen::AddSpace);
        assert_eq!(cx.debug_bounds("stage-back"), None, "no way back");
    }
}
