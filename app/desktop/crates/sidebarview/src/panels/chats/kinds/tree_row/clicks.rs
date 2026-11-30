use std::rc::Rc;

use gpui::{ClickEvent, Stateful, StatefulInteractiveElement, Styled};
use sidebar::RowId;

use crate::sidebar::{RowAction, RowHandler};

fn menu_action(
    row: &RowId,
    at: gpui::Point<gpui::Pixels>,
) -> RowAction {
    RowAction::Menu {
        row: row.clone(),
        at,
    }
}

pub(super) fn with_menu(
    shell: Stateful<gpui::Div>,
    row: &RowId,
    handler: &RowHandler,
) -> Stateful<gpui::Div> {
    let (row, handler) = (row.clone(), Rc::clone(handler));
    ui::on_context_click(shell, move |at, window, cx| {
        handler(menu_action(&row, at), window, cx);
    })
}

pub(super) fn pick_on_click(
    shell: Stateful<gpui::Div>,
    row: RowId,
    handler: RowHandler,
) -> Stateful<gpui::Div> {
    let shell = shell.cursor_pointer();
    shell.on_click(move |_, window, cx| handler(RowAction::Open(row.clone()), window, cx))
}

pub(super) fn open_on_click(
    shell: Stateful<gpui::Div>,
    row: RowId,
    handler: RowHandler,
) -> Stateful<gpui::Div> {
    shell.on_click(move |event: &ClickEvent, window, cx| {
        let action = match event.click_count() {
            0 | 1 => RowAction::Open(row.clone()),
            _ => RowAction::Rename(row.clone()),
        };
        handler(action, window, cx);
    })
}

#[cfg(test)]
mod tests {
    use gpui::{
        InteractiveElement as _, MouseButton, MouseDownEvent, MouseUpEvent, TestAppContext,
        VisualTestContext, div, point, px,
    };

    use super::*;
    use crate::test_support::{mount, recording_handler};

    type Wire = fn(Stateful<gpui::Div>, RowId, RowHandler) -> Stateful<gpui::Div>;

    fn wired(
        cx: &mut TestAppContext,
        wire: Wire,
        handler: RowHandler,
    ) -> &mut VisualTestContext {
        mount(cx, move |_, _| {
            let shell = div().id("row").w_full().h(px(40.0));
            wire(shell, RowId::from("chat"), Rc::clone(&handler))
        })
    }

    fn double_click(cx: &mut VisualTestContext) {
        let position = point(px(20.0), px(20.0));
        let button = MouseButton::Left;
        let down = MouseDownEvent {
            button,
            position,
            click_count: 2,
            ..MouseDownEvent::default()
        };
        let up = MouseUpEvent {
            button,
            position,
            click_count: 2,
            ..MouseUpEvent::default()
        };
        cx.simulate_event(down);
        cx.simulate_event(up);
    }

    #[gpui::test]
    fn a_second_click_renames_only_a_row_with_its_own_gestures(cx: &mut TestAppContext) {
        let row = || RowId::from("chat");
        let cases: [(Wire, RowAction); 2] = [
            (open_on_click, RowAction::Rename(row())),
            (pick_on_click, RowAction::Open(row())),
        ];
        for (wire, wanted) in cases {
            let (handler, seen) = recording_handler();
            let cx = wired(&mut *cx, wire, handler);
            double_click(cx);
            assert_eq!(*seen.borrow(), vec![wanted]);
        }
    }
}
