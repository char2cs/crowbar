use std::time::{Duration, Instant};

use crate::session::Command;
use crate::session::ProjectId;
use crate::session::Row;
use crate::session::RowId;
use crate::view::tree::Tree;
use crate::view::tree::editing::Editing;
use crate::view::tree::removal::Confirmation;
use crate::view::tree::removal::Removals;

impl Tree {
    #[must_use]
    pub fn removals(&self) -> &Removals {
        &self.removals
    }

    pub fn request_removal(
        &mut self,
        row: &Row,
        now: Instant,
    ) {
        self.shape.change();
        self.removals.request(row, now);
        self.stop_editing_of(&row.id);
    }

    pub fn request_removal_run(
        &mut self,
        row: &Row,
        run: &Command,
        now: Instant,
    ) {
        self.shape.change();
        self.removals.request_run(row, run, now);
        self.stop_editing_of(&row.id);
    }

    pub fn await_removal_modal(
        &mut self,
        row: &Row,
        now: Instant,
    ) {
        self.shape.change();
        self.removals.await_modal(row, now);
        self.stop_editing_of(&row.id);
    }

    fn stop_editing_of(
        &mut self,
        row: &RowId,
    ) {
        if self.editing.row() == Some(row) {
            self.editing = Editing::Nothing;
        }
    }

    pub fn hide_removal(
        &mut self,
        row: &RowId,
    ) {
        self.shape.change();
        self.removals.hide(row);
    }

    pub fn request_project_removal(
        &mut self,
        project: ProjectId,
        label: &str,
    ) {
        self.removals.request_project(project, label);
    }

    pub fn keep(
        &mut self,
        row: &RowId,
    ) {
        self.shape.change();
        self.removals.keep(row);
    }

    pub fn cancel_removal(&mut self) {
        self.shape.change();
        self.removals.cancel();
    }

    pub fn accept_removal(&mut self) -> Option<Confirmation> {
        self.shape.change();
        self.removals.accept()
    }

    pub fn take_due_removals(
        &mut self,
        now: Instant,
    ) -> Vec<(RowId, Command)> {
        self.shape.change();
        self.removals.take_due(now)
    }

    #[must_use]
    pub fn next_removal_in(
        &self,
        now: Instant,
    ) -> Option<Duration> {
        let deadline = self.removals.tray().next_deadline()?;
        Some(deadline.saturating_duration_since(now))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::RowKind;
    use crate::view::tree::removal::RemovalTray;

    fn folder() -> Row {
        Row::new("f", RowKind::Folder, 1, "docs")
    }

    fn refused() -> (Tree, Row) {
        let (mut tree, row) = (Tree::default(), folder());
        let now = Instant::now();
        tree.request_removal(&row, now);
        let due = tree.take_due_removals(now + RemovalTray::DRAIN);
        assert_eq!(due.len(), 1, "the countdown sends the delete");
        tree.keep(&row.id);
        (tree, row)
    }

    #[test]
    fn a_due_row_is_sent_with_what_it_was_held_for() {
        let run = Command::RunHeldRowAction {
            row: RowId::from("g"),
            extension: "git".into(),
            action: "git.discard".into(),
        };
        let (mut tree, now) = (Tree::default(), Instant::now());
        assert_eq!(tree.next_removal_in(now), None);
        tree.request_removal(&folder(), now);
        let other = Row::new("g", RowKind::Chat, 1, "talk");
        let later = Duration::from_secs(1);
        tree.request_removal_run(&other, &run, now + later);
        assert_eq!(tree.next_removal_in(now), Some(RemovalTray::DRAIN));
        let over = now + RemovalTray::DRAIN;
        let plain = Command::CommitRemoval(RowId::from("f"));
        assert_eq!(tree.take_due_removals(over), [(RowId::from("f"), plain)]);
        assert_eq!(tree.next_removal_in(over), Some(later));
        let due = tree.take_due_removals(over + later);
        assert_eq!(due, [(RowId::from("g"), run)]);
        assert_eq!(tree.next_removal_in(over + later), None);
    }

    fn cancelled() -> (Tree, Row) {
        let mut tree = Tree::default();
        tree.request_project_removal(ProjectId::from("p"), "Demo");
        tree.cancel_removal();
        (tree, folder())
    }

    type Settled = (&'static str, fn() -> (Tree, Row));

    const CASES: [Settled; 2] = [("cancelled", cancelled), ("refused", refused)];

    #[test]
    fn a_cancelled_question_or_a_refused_delete_shows_the_row_again() {
        for (name, settle) in CASES {
            let (tree, row) = settle();
            assert!(
                tree.removals().confirmation().is_none(),
                "{name}: no question"
            );
            let shown = tree.visible(std::slice::from_ref(&row));
            assert_eq!(shown.len(), 1, "{name}: the row is back");
            assert!(shown.iter().all(|entry| entry.removal.is_none()), "{name}");
        }
    }

    #[test]
    fn a_space_removal_waits_for_its_confirmation_and_cancel_drops_it() {
        let mut tree = Tree::default();
        tree.request_project_removal(ProjectId::from("p"), "Demo");
        let asked = tree.removals().confirmation().map(|c| c.project.clone());
        assert_eq!(asked, Some(ProjectId::from("p")));
        tree.cancel_removal();
        assert!(tree.removals().confirmation().is_none(), "cancel drops it");
        tree.request_project_removal(ProjectId::from("p"), "Demo");
        let accepted = tree.accept_removal().map(|c| c.project);
        assert_eq!(accepted, Some(ProjectId::from("p")));
        assert!(tree.accept_removal().is_none(), "accepted once");
    }
}
