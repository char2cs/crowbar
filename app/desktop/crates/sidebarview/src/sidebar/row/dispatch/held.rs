use gpui::Context;
use sidebar::{Command, RowId};

use crate::sidebar::Sidebar;

impl Sidebar {
    pub fn hold_then(
        &mut self,
        id: &RowId,
        run: &Command,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((tree, row)) = self.listed_row_anywhere(id) else {
            return;
        };
        let held = tree.taken_by(id, Some(run));
        self.tree.request_removal_run(&row, run, self.clock.now());
        self.schedule_removals(cx);
        cx.emit(crate::Event::Held(held));
        cx.notify();
    }

    pub fn hold_for_modal(
        &mut self,
        id: &RowId,
        run: &Command,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((_, row)) = self.listed_row_anywhere(id) else {
            return;
        };
        self.tree.await_removal_modal(&row, run, self.clock.now());
        cx.notify();
    }

    #[must_use]
    pub fn held_run(
        &self,
        id: &RowId,
    ) -> Option<Command> {
        self.tree.removals().tray().get(id)?.run.clone()
    }

    pub fn hide_held(
        &mut self,
        id: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.tree.hide_removal(id);
        cx.notify();
    }

    pub fn restore_held(
        &mut self,
        id: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.tree.keep(id);
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::Instant;

    use sidebar::{Deadline, Intent, RemovalTray, Row, RowKind};

    use super::*;
    use crate::test_support::prelude::*;

    fn run_item() -> Command {
        Command::RunHeldRowAction {
            row: RowId::from("chat"),
            extension: "git".into(),
            action: "git.discard".into(),
        }
    }

    fn deadline(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Option<Deadline> {
        sidebar.read_with(cx, |this, _| {
            let tray = this.tree.removals().tray();
            tray.get(&RowId::from("chat")).map(|hold| hold.deadline)
        })
    }

    #[gpui::test]
    fn a_held_item_runs_its_own_command_when_the_countdown_ends(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference());
        let reading = Rc::new(Cell::new(Instant::now()));
        let seen = Rc::clone(&reading);
        sidebar.update(cx, |this, cx| {
            this.clock = Rc::new(move || seen.get());
            this.hold_then(&RowId::from("chat"), &run_item(), cx);
        });
        assert!(matches!(deadline(&sidebar, cx), Some(Deadline::At(_))));
        reading.set(reading.get() + RemovalTray::DRAIN);
        cx.executor().advance_clock(RemovalTray::DRAIN);
        cx.run_until_parked();
        assert_eq!(recorder.sent(), vec![run_item()], "its item, not a delete");
    }

    #[gpui::test]
    fn a_held_item_names_only_the_rows_its_extension_removes(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let discard =
            r#"[{"id":"git.discard","extension":"git","placement":"menu","on":"always"}]"#;
        let offered = |id: &str, depth: u8| Row {
            actions: slotview::Action::read_all(discard).expect("the declared item"),
            ..git_thread(id, depth)
        };
        let listed = vec![
            offered("far", 0),
            Row::new("talk", RowKind::Chat, 1, "Talk"),
            offered("below", 1),
            git_thread("locked", 1),
            Row::new("mine", RowKind::Folder, 1, "Mine"),
        ];
        recorder.fill("website", listed);
        let held = Rc::new(std::cell::RefCell::new(Vec::new()));
        let seen = Rc::clone(&held);
        let record = move |_, event: &crate::Event, _: &mut gpui::App| {
            seen.borrow_mut().push(event.clone());
        };
        let _subscription = cx.update(|_, cx| cx.subscribe(&sidebar, record));
        sidebar.update(cx, |this, cx| {
            this.data_changed(cx);
            this.hold_then(&RowId::from("far"), &run_item(), cx);
        });
        let gone = ["far", "talk", "below"].map(RowId::from).to_vec();
        assert_eq!(*held.borrow(), [crate::Event::Held(gone)]);
    }

    #[gpui::test]
    fn an_item_of_a_row_in_another_space_is_held_and_run(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.fill("website", vec![Row::new("far", RowKind::Chat, 0, "Far")]);
        let far = RowId::from("far");
        sidebar.update(cx, |this, cx| {
            this.data_changed(cx);
            this.hold_then(&far, &run_item(), cx);
        });
        let held = sidebar.read_with(cx, |this, _| this.held_run(&far));
        assert_eq!(held, Some(run_item()));
        sidebar.update(cx, |this, cx| {
            this.restore_held(&far, cx);
            this.hold_for_modal(&far, &run_item(), cx);
        });
        let waiting = sidebar.read_with(cx, |this, _| {
            let tray = this.tree.removals().tray();
            tray.get(&far).map(|hold| hold.deadline)
        });
        assert_eq!(waiting, Some(Deadline::AwaitsConfirmation));
    }

    #[gpui::test]
    fn only_a_row_held_for_an_item_reports_that_item_as_its_run(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let chat = RowId::from("chat");
        assert_eq!(sidebar.read_with(cx, |this, _| this.held_run(&chat)), None);
        sidebar.update(cx, |this, cx| this.hold_then(&chat, &run_item(), cx));
        let held = sidebar.read_with(cx, |this, _| this.held_run(&chat));
        assert_eq!(held, Some(run_item()));
        sidebar.update(cx, |this, cx| this.restore_held(&chat, cx));
        assert_eq!(sidebar.read_with(cx, |this, _| this.held_run(&chat)), None);
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::RequestRemoval(chat.clone()), window, cx);
        });
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.held_run(&chat)),
            None,
            "a plain delete runs no item"
        );
    }

    #[gpui::test]
    fn a_row_under_its_modal_waits_then_hides_on_a_result_or_returns_on_a_cancel(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let chat = RowId::from("chat");
        sidebar.update(cx, |this, cx| this.hold_for_modal(&chat, &run_item(), cx));
        assert_eq!(deadline(&sidebar, cx), Some(Deadline::AwaitsConfirmation));
        sidebar.update(cx, |this, cx| this.hide_held(&chat, cx));
        assert_eq!(deadline(&sidebar, cx), Some(Deadline::Committed));
        sidebar.update(cx, |this, cx| this.restore_held(&chat, cx));
        assert_eq!(deadline(&sidebar, cx), None, "back as it was");
        let queue = sidebar.read_with(cx, |this, _| this.toasts.clone());
        assert_eq!(queue.read_with(cx, |queue, _| queue.len()), 0, "no toast");
    }
}
