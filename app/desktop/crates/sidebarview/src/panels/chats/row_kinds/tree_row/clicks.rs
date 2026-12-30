use std::rc::Rc;

use gpui::{ClickEvent, Stateful, StatefulInteractiveElement, Styled};
use sidebar::{Anchoring, Command, Intent, Row, RowId};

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

pub(in crate::panels::chats::row_kinds) fn with_menu(
    shell: Stateful<gpui::Div>,
    row: &RowId,
    handler: &RowHandler,
) -> Stateful<gpui::Div> {
    let (row, handler) = (row.clone(), Rc::clone(handler));
    ui::on_context_click(shell, move |at, window, cx| {
        handler(menu_action(&row, at), window, cx);
    })
}

pub(in crate::panels::chats::row_kinds) fn pick_on_click(
    shell: Stateful<gpui::Div>,
    row: RowId,
    handler: RowHandler,
) -> Stateful<gpui::Div> {
    let shell = shell.cursor_pointer();
    shell.on_click(move |_, window, cx| handler(RowAction::Open(row.clone()), window, cx))
}

fn click_action(
    row: &Row,
    clicks: usize,
) -> Option<RowAction> {
    let id = row.id.clone();
    let single = clicks <= 1;
    match (single, row.greyed, row.view.is_some()) {
        (_, true, _) => None,
        (true, _, true) => Some(RowAction::Intent(Intent::Send(Command::EnterFolder(id)))),
        (true, _, false) => Some(RowAction::Open(id)),
        (false, _, _) => (row.anchoring == Anchoring::Loose).then_some(RowAction::Rename(id)),
    }
}

pub(super) fn open_on_click(
    shell: Stateful<gpui::Div>,
    row: Rc<Row>,
    handler: RowHandler,
) -> Stateful<gpui::Div> {
    shell.on_click(move |event: &ClickEvent, window, cx| {
        let action = click_action(&row, event.click_count());
        dispatch(action, &handler, (window, cx));
    })
}

fn dispatch(
    action: Option<RowAction>,
    handler: &RowHandler,
    (window, cx): (&mut gpui::Window, &mut gpui::App),
) {
    let Some(action) = action else {
        return;
    };
    handler(action, window, cx);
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

    fn open_a_chat(
        shell: Stateful<gpui::Div>,
        id: RowId,
        handler: RowHandler,
    ) -> Stateful<gpui::Div> {
        let row = Row::new(id, sidebar::RowKind::Chat, 0, "Chat");
        open_on_click(shell, Rc::new(row), handler)
    }

    fn folder(view: Option<&str>) -> Row {
        let mut row = Row::new("f", sidebar::RowKind::Folder, 0, "Release");
        row.view = view.map(str::to_owned);
        row
    }

    fn anchored(mut row: Row) -> Row {
        row.anchoring = Anchoring::Anchored;
        row
    }

    fn greyed(mut row: Row) -> Row {
        row.greyed = true;
        row
    }

    #[test]
    fn a_click_enters_an_enterable_folder_and_a_greyed_row_answers_to_none() {
        let id = || RowId::from("f");
        let enter = || RowAction::Intent(Intent::Send(Command::EnterFolder(id())));
        let cases = [
            (
                "a plain folder",
                folder(None),
                1,
                Some(RowAction::Open(id())),
            ),
            (
                "an enterable folder",
                folder(Some("board")),
                1,
                Some(enter()),
            ),
            (
                "renaming an enterable folder",
                folder(Some("board")),
                2,
                Some(RowAction::Rename(id())),
            ),
            (
                "a greyed enterable folder",
                greyed(folder(Some("board"))),
                1,
                None,
            ),
            ("a greyed row inside it", greyed(folder(None)), 2, None),
            ("renaming an anchored row", anchored(folder(None)), 2, None),
        ];
        for (name, row, clicks, expected) in cases {
            assert_eq!(click_action(&row, clicks), expected, "{name}");
        }
    }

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
            (open_a_chat, RowAction::Rename(row())),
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
