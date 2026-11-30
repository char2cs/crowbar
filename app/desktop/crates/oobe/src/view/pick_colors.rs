use gpui::{
    AnyView, BoxShadow, Context, Div, InteractiveElement as _, ParentElement as _, Pixels,
    SharedString, Styled as _, div, point, px, rgb, rgba,
};
use ui::{StageAction, StagePanel, radius};

use super::View;
use crate::look::{COLORS_CAPTION, COLORS_TITLE, START_LABEL};

const CARD_WIDTH: Pixels = px(364.0);
const SHADE: u32 = 0x0000_0073;
const SHADE_DROP: Pixels = px(20.0);
const SHADE_BLUR: Pixels = px(50.0);
const SHADE_SPREAD: Pixels = px(-22.0);
const FAILURE_INK: u32 = 0x00c4_302b;
const FAILURE_TEXT: Pixels = px(13.0);
const FAILURE_GAP: Pixels = px(12.0);

fn card(colors: AnyView) -> Div {
    let shade = BoxShadow {
        color: rgba(SHADE).into(),
        offset: point(px(0.0), SHADE_DROP),
        blur_radius: SHADE_BLUR,
        spread_radius: SHADE_SPREAD,
        inset: false,
    };
    div()
        .flex_none()
        .w(CARD_WIDTH)
        .rounded(radius::XXL)
        .shadow(vec![shade])
        .debug_selector(|| "oobe-colors".into())
        .child(colors)
}

fn failure_line(reason: SharedString) -> Div {
    div()
        .w(CARD_WIDTH)
        .text_center()
        .text_size(FAILURE_TEXT)
        .text_color(rgb(FAILURE_INK))
        .debug_selector(|| "oobe-failure".into())
        .child(reason)
}

impl View {
    pub(super) fn pick_colors(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> StagePanel {
        let body = div()
            .flex()
            .flex_col()
            .items_center()
            .gap(FAILURE_GAP)
            .child(card(self.colors.clone()))
            .children(self.failure.clone().map(failure_line));
        let (me, back) = (cx.entity(), cx.entity());
        let mut start = StageAction::primary("oobe-start", START_LABEL)
            .on_press(move |_, cx| me.update(cx, View::advance));
        if !self.addable() {
            start = start.blocked();
        }
        StagePanel::new(COLORS_TITLE)
            .paragraph(COLORS_CAPTION)
            .back(move |_, cx| back.update(cx, View::back))
            .body(body)
            .action(start)
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;

    use crate::event::Event;
    use crate::screen::Screen;
    use crate::test_support::FakeCheck;
    use crate::view::tests::{acme, choose, events, open, open_adding, press};

    #[gpui::test]
    fn nothing_is_created_before_start_building(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open(cx, Screen::AddSpace, &check);
        let seen = events(&view, cx);
        choose(&view, cx);
        press(cx, "oobe-continue");
        assert_eq!(seen.borrow().as_slice(), []);
        view.read_with(cx, |view, _| assert_eq!(view.requested(), None));
        press(cx, "oobe-start");
        assert_eq!(seen.borrow().as_slice(), [Event::CreateSpace]);
        view.read_with(cx, |view, _| assert_eq!(view.requested(), Some(&acme())));
    }

    #[gpui::test]
    fn start_building_waits_while_the_folder_is_being_added(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open_adding(cx, (Screen::PickColors, "/work/acme"), &check);
        let seen = events(&view, cx);
        choose(&view, cx);
        press(cx, "oobe-start");
        assert_eq!(seen.borrow().as_slice(), []);
    }

    #[gpui::test]
    fn a_failed_creation_is_shown_on_the_colour_step(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open(cx, Screen::PickColors, &check);
        choose(&view, cx);
        assert_eq!(cx.debug_bounds("oobe-failure"), None);
        view.update(cx, |view, cx| view.failed("nope".into(), cx));
        cx.run_until_parked();
        assert!(cx.debug_bounds("oobe-failure").is_some(), "said");
        press(cx, "oobe-start");
        assert_eq!(cx.debug_bounds("oobe-failure"), None, "cleared by a press");
    }
}
