use std::rc::Rc;

use gpui::{Context, Pixels, Point};
use layout::Rect;
use protocol::PaneId;

use crate::layout_view::LayoutView;
use crate::layout_view::pane::cell::pane_cell::{CellAction, PressableParts};
use crate::layout_view::pane::handle::handle_button::HandleAction;
use crate::layout_view::pane::hover::hover_source::HoverSource;

impl LayoutView {
    pub(crate) fn enter_action(
        (source, pane): (HoverSource, &PaneId),
        cx: &mut Context<'_, Self>,
    ) -> CellAction {
        let (view, pane) = (cx.entity(), pane.clone());
        Rc::new(move |_, cx| view.update(cx, |this, cx| this.pointer_entered((source, &pane), cx)))
    }

    pub(crate) fn leave_action(
        (source, pane): (HoverSource, &PaneId),
        cx: &mut Context<'_, Self>,
    ) -> CellAction {
        let (view, pane) = (cx.entity(), pane.clone());
        Rc::new(move |_, cx| view.update(cx, |this, cx| this.pointer_left((source, &pane), cx)))
    }

    pub(crate) fn press_action(
        (shown, parts): (&PaneId, PressableParts),
        cx: &mut Context<'_, Self>,
    ) -> CellAction {
        let (view, shown) = (cx.entity(), shown.clone());
        Rc::new(move |window, cx| {
            let press = (&shown, &parts, window.mouse_position());
            view.update(cx, |this, cx| this.pressed_at(press, cx));
        })
    }

    fn pressed_at(
        &mut self,
        (shown, parts, position): (&PaneId, &PressableParts, Point<Pixels>),
        cx: &mut Context<'_, Self>,
    ) {
        let pane = under(parts, self.local_point(position)).unwrap_or(shown);
        self.pane_pressed(pane, cx);
    }

    pub(crate) fn detach_action(
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> HandleAction {
        let (view, pane) = (cx.entity(), pane.clone());
        Rc::new(move |_, cx| view.update(cx, |this, cx| this.detach(&pane, cx)))
    }

    pub(crate) fn close_action(
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> HandleAction {
        let (view, pane) = (cx.entity(), pane.clone());
        Rc::new(move |_, cx| view.update(cx, |_, cx| Self::close(&pane, cx)))
    }
}

fn under(
    parts: &PressableParts,
    (x, y): (f32, f32),
) -> Option<&PaneId> {
    let holds = |(at, _): &&(Rect, PaneId)| {
        let across = (at.x..at.x + at.width).contains(&x);
        let down = (at.y..at.y + at.height).contains(&y);
        across && down
    };
    parts.iter().flatten().find(holds).map(|(_, pane)| pane)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layout::Edge;

    use super::*;
    use crate::test_support::{layout_of, open, pane_id};

    #[gpui::test]
    fn the_enter_and_leave_actions_move_the_hover_to_their_pane_and_off_it(
        cx: &mut TestAppContext
    ) {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let harness = open(cx, &layout);
        let (view, cx) = (harness.view, harness.cx);
        let (enter, leave) = view.update(cx, |_, cx| {
            (
                LayoutView::enter_action((HoverSource::Cell, &pane_id("a")), cx),
                LayoutView::leave_action((HoverSource::Cell, &pane_id("a")), cx),
            )
        });
        cx.update(|window, cx| enter(window, cx));
        let entered = view.read_with(cx, |view, _| view.hover.pane().cloned());
        cx.update(|window, cx| leave(window, cx));
        let left = view.read_with(cx, |view, _| view.hover.pane().cloned());
        assert_eq!((entered, left), (Some(pane_id("a")), None), "enter, leave");
    }

    #[gpui::test]
    fn the_press_action_focuses_the_pane_and_close_removes_it(cx: &mut TestAppContext) {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        let (press, close) = view.update(cx, |_, cx| {
            (
                LayoutView::press_action((&pane_id("a"), [None, None]), cx),
                LayoutView::close_action(&pane_id("a"), cx),
            )
        });
        cx.update(|window, cx| {
            press(window, cx);
            close(window, cx);
        });
        assert_eq!(commands.borrow().len(), 2, "one command per action");
    }
}
