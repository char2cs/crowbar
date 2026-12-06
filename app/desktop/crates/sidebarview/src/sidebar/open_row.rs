use gpui::Context;
use sidebar::{Command, RowId};

use crate::sidebar::{Event, Sidebar};

impl Sidebar {
    pub(crate) fn open_row(
        &mut self,
        id: RowId,
        cx: &mut Context<'_, Self>,
    ) {
        if self.row(&id).is_some_and(|row| row.is_container()) {
            self.tree.toggle_fold(&id);
            self.changed(cx);
            return;
        }
        cx.emit(Event::PressedOpen);
        self.close_overview(cx);
        self.send(Command::OpenRow(id), cx);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use super::*;
    use crate::sidebar::row_action::RowAction;
    use crate::test_support::prelude::*;

    fn opened(
        cx: &mut TestAppContext,
        row: &str,
    ) -> (usize, Vec<Command>, Vec<Event>) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        let events = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&events);
        let record =
            move |_, event: &Event, _: &mut gpui::App| sink.borrow_mut().push(event.clone());
        cx.update(|_, cx| cx.subscribe(&sidebar, record).detach());
        sidebar.update_in(cx, |this, window, cx| {
            this.act(RowAction::Open(RowId::from(row)), window, cx);
        });
        cx.run_until_parked();
        let folded = sidebar.read_with(cx, |this, _| this.tree.folded().count());
        (folded, recorder.sent(), events.take())
    }

    #[gpui::test]
    fn a_checkout_opens_as_its_chat_and_a_container_folds(cx: &mut TestAppContext) {
        const CASES: &[(&str, bool)] = &[("chat", false), ("demo", true), ("main", true)];
        for (row, folds) in CASES {
            let (folded, sent, events) = opened(cx, row);
            assert_eq!(folded == 1, *folds, "{row} folds");
            let opens = sent == vec![Command::OpenRow(RowId::from(*row))];
            assert_eq!(opens, !*folds, "{row} opens");
            let said = events.contains(&Event::PressedOpen);
            assert_eq!(
                said, !*folds,
                "{row}: the press that opened it is not the shell's"
            );
        }
    }
}
