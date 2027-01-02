use std::time::Instant;

use crate::session::Command;
use crate::session::Row;
use crate::session::RowId;
use crate::view::tree::removal::deletion::removals::Removals;

impl Removals {
    pub(crate) fn request_run(
        &mut self,
        row: &Row,
        run: &Command,
        now: Instant,
    ) {
        self.request(row, now);
        self.tray.run_on_due(&row.id, run, now);
    }

    pub(crate) fn await_modal(
        &mut self,
        row: &Row,
        run: &Command,
        now: Instant,
    ) {
        if self.tray.get(&row.id).is_none() {
            self.request(row, now);
        }
        self.tray.await_modal(&row.id, run);
    }

    pub(crate) fn hide(
        &mut self,
        row: &RowId,
    ) {
        self.tray.commit(row);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;
    use crate::view::tree::removal::deletion::Deadline;

    fn run() -> Command {
        Command::RunHeldRowAction {
            row: RowId::from("r"),
            extension: "git".into(),
            action: "git.remove".into(),
        }
    }

    fn deadline(removals: &Removals) -> Option<Deadline> {
        removals
            .tray()
            .get(&RowId::from("r"))
            .map(|hold| hold.deadline)
    }

    #[test]
    fn a_held_run_never_asks_the_core_confirmation_and_a_modal_row_waits_then_hides() {
        let now = Instant::now();
        let row = Row::new("r", RowKind::Folder, 0, "demo");
        let mut removals = Removals::default();
        removals.request_run(&row, &run(), now);
        assert!(removals.confirmation().is_none(), "no core dialog");
        assert!(matches!(deadline(&removals), Some(Deadline::At(_))));
        removals.await_modal(&row, &run(), now);
        assert_eq!(deadline(&removals), Some(Deadline::AwaitsConfirmation));
        removals.hide(&row.id);
        assert_eq!(deadline(&removals), Some(Deadline::Committed));
    }
}
