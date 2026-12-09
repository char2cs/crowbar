use gpui::{
    AnyElement, App, Context, Div, FontWeight, IntoElement as _, ParentElement as _, Pixels,
    Styled as _, Window, div, px, rgb, white,
};
use store::Tool;
use ui::{FlickerSpinner, StageAction, StagePanel, Surface, Theme};

use super::View;
use crate::check_status::{CheckStatus, description, label};
use crate::look::{CHECK_CAPTION, CHECK_TITLE, CONTINUE_LABEL, GIT_BLOCKED, RETRY_LABEL};

const CARDS_WIDTH: Pixels = px(420.0);
const CARDS_GAP: Pixels = px(12.0);
const CARD_HEIGHT: Pixels = px(66.0);
const CARD_SIDE: Pixels = px(20.0);
const CARD_ENDS: Pixels = px(10.0);
const CARD_CORNER: Pixels = px(18.0);
const CARD_GAP: Pixels = px(12.0);
const NAME_TEXT: Pixels = px(14.0);
const NOTE_TEXT: Pixels = px(12.0);
const NOTE_LINE: Pixels = px(17.0);
const MARK: Pixels = px(18.0);
const MARK_TEXT: Pixels = px(11.0);
const BLOCKED_GAP: Pixels = px(8.0);

fn mark(
    tool: Tool,
    status: CheckStatus,
) -> AnyElement {
    let Some((shade, glyph)) = status.badge() else {
        return FlickerSpinner::new(label(tool))
            .size(MARK)
            .into_any_element();
    };
    div()
        .flex_none()
        .flex()
        .items_center()
        .justify_center()
        .size(MARK)
        .rounded_full()
        .bg(rgb(shade))
        .text_color(white())
        .text_size(MARK_TEXT)
        .font_weight(FontWeight::BOLD)
        .child(glyph)
        .into_any_element()
}

impl View {
    fn card(
        &self,
        tool: Tool,
        window: &Window,
        cx: &App,
    ) -> Div {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let report = self.source.report(tool);
        let name = div()
            .text_size(NAME_TEXT)
            .font_weight(FontWeight::SEMIBOLD)
            .child(label(tool));
        let note = div()
            .text_size(NOTE_TEXT)
            .line_height(NOTE_LINE)
            .text_color(palette.muted_foreground())
            .child(description(tool, report.as_ref()));
        div()
            .flex()
            .items_center()
            .gap(CARD_GAP)
            .w_full()
            .min_h(CARD_HEIGHT)
            .px(CARD_SIDE)
            .py(CARD_ENDS)
            .rounded(CARD_CORNER)
            .bg(palette.background())
            .border_1()
            .border_color(palette.border())
            .child(
                div()
                    .flex()
                    .flex_col()
                    .flex_1()
                    .min_w_0()
                    .child(name)
                    .child(note),
            )
            .child(mark(tool, self.status_of(tool)))
    }

    fn git_note(
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let me = cx.entity();
        let again = StageAction::quiet("oobe-recheck", RETRY_LABEL)
            .compact()
            .on_press(move |_, cx| me.update(cx, View::recheck));
        let danger = Theme::of(window, cx).palette(Surface::Window).destructive();
        div()
            .flex()
            .flex_col()
            .items_center()
            .gap(BLOCKED_GAP)
            .text_size(NOTE_TEXT)
            .child(div().text_color(danger).child(GIT_BLOCKED))
            .child(again)
    }

    pub(super) fn system_check(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> StagePanel {
        let blocked = self.is_blocked().then(|| Self::git_note(window, cx));
        let cards = div()
            .flex()
            .flex_col()
            .gap(CARDS_GAP)
            .w_full()
            .max_w(CARDS_WIDTH)
            .children(Tool::ALL.iter().map(|tool| self.card(*tool, window, cx)))
            .children(blocked);
        let me = cx.entity();
        let mut proceed = StageAction::primary("oobe-continue", CONTINUE_LABEL)
            .on_press(move |_, cx| me.update(cx, View::advance));
        if !self.git_ready() {
            proceed = proceed.blocked();
        }
        StagePanel::new(CHECK_TITLE)
            .paragraph(CHECK_CAPTION)
            .body(cards)
            .action(proceed)
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use store::ToolReport;

    use super::*;
    use crate::screen::Screen;
    use crate::test_support::FakeCheck;
    use crate::view::tests::open;

    fn offers_another_check(
        cx: &mut TestAppContext,
        git: &ToolReport,
    ) -> bool {
        let check = Rc::new(FakeCheck::default());
        for tool in Tool::ALL {
            check.answer(tool, git.clone());
        }
        let (_, window) = open(cx, Screen::SystemCheck, &check);
        window.debug_bounds("oobe-recheck").is_some()
    }

    #[gpui::test]
    fn check_again_shows_only_once_git_turns_out_to_be_missing(cx: &mut TestAppContext) {
        let installed = ToolReport {
            installed: true,
            ..ToolReport::default()
        };
        let cases = [(installed, false), (ToolReport::default(), true)];
        for (git, offered) in cases {
            assert_eq!(offers_another_check(cx, &git), offered, "{git:?}");
        }
    }
}
