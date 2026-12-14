use std::time::Instant;

use crate::shell::Command;
use crate::shell::Row;
use crate::shell::RowId;
use crate::tree::deletion::removals::Removals;

impl Removals {
    pub(crate) fn request_run(
        &mut self,
        row: &Row,
        run: &Command,
        now: Instant,
    ) -> bool {
        let held = self.request(row, now);
        if held {
            self.confirmation = None;
            self.tray.run_on_due(&row.id, run, now);
        }
        held
    }

    pub(crate) fn await_modal(
        &mut self,
        row: &Row,
        now: Instant,
    ) -> bool {
        if self.tray.get(&row.id).is_none() && !self.request(row, now) {
            return false;
        }
        self.confirmation = None;
        self.tray.await_modal(&row.id);
        true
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
    use crate::shell::RowKind;
    use crate::tree::deletion::Deadline;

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
        let row = Row::new("r", RowKind::RepoHeader, 0, "demo");
        let mut removals = Removals::default();
        assert!(removals.request_run(&row, &run(), now));
        assert!(removals.confirmation().is_none(), "no core dialog");
        assert!(matches!(deadline(&removals), Some(Deadline::At(_))));
        assert!(removals.await_modal(&row, now));
        assert_eq!(deadline(&removals), Some(Deadline::AwaitsConfirmation));
        removals.hide(&row.id);
        assert_eq!(deadline(&removals), Some(Deadline::Committed));
    }

    #[test]
    fn a_locked_branch_has_nothing_to_hold() {
        let mut row = Row::new("r", RowKind::Branch, 1, "b");
        row.lock = crate::shell::Lock::Locked;
        let mut removals = Removals::default();
        assert!(!removals.await_modal(&row, Instant::now()));
    }
}
