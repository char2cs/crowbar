use std::time::Instant;

use crate::shell::Command;
use crate::shell::ProjectId;
use crate::shell::Row;
use crate::shell::RowId;
use crate::tree::Tree;
use crate::tree::deletion::Confirmation;
use crate::tree::deletion::Removals;
use crate::tree::editing::Editing;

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
        if self.removals.request(row, now) && self.editing.row() == Some(&row.id) {
            self.editing = Editing::Nothing;
        }
    }

    pub fn request_removal_run(
        &mut self,
        row: &Row,
        run: &Command,
        now: Instant,
    ) {
        self.shape.change();
        if self.removals.request_run(row, run, now) && self.editing.row() == Some(&row.id) {
            self.editing = Editing::Nothing;
        }
    }

    pub fn await_removal_modal(
        &mut self,
        row: &Row,
        now: Instant,
    ) {
        self.shape.change();
        if self.removals.await_modal(row, now) && self.editing.row() == Some(&row.id) {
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
    ) -> Vec<RowId> {
        self.shape.change();
        self.removals.take_due(now)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::Command;
    use crate::shell::RowKind;
    use crate::tree::deletion::RemovalTarget;
    use crate::tree::deletion::RemovalTray;

    fn workspace() -> Row {
        Row::new("ws", RowKind::Branch, 1, "feature/x")
    }

    fn sent(
        tree: &mut Tree,
        row: &Row,
    ) {
        let now = Instant::now();
        tree.request_removal(row, now);
        let due = tree.take_due_removals(now + RemovalTray::DRAIN);
        assert_eq!(due, vec![row.id.clone()], "the countdown sends the delete");
    }

    fn repository() -> Row {
        Row::new("repo", RowKind::RepoHeader, 0, "demo")
    }

    #[test]
    fn a_confirmed_repository_removal_hides_the_row_and_sends_one_command() {
        let (mut tree, row) = (Tree::default(), repository());
        tree.request_removal(&row, Instant::now());
        let accepted = tree.accept_removal().map(|c| c.command());
        assert_eq!(accepted, Some(Command::CommitRemoval(row.id.clone())));
        assert!(
            tree.visible(&[row]).is_empty(),
            "hidden while it is deleted"
        );
    }

    fn cancelled() -> (Tree, Row) {
        let mut tree = Tree::default();
        tree.request_removal(&repository(), Instant::now());
        tree.cancel_removal();
        (tree, repository())
    }

    fn refused() -> (Tree, Row) {
        let (mut tree, row) = (Tree::default(), workspace());
        sent(&mut tree, &row);
        tree.keep(&row.id);
        (tree, row)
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
        let asked = tree.removals().confirmation().map(|c| c.target.clone());
        assert_eq!(asked, Some(RemovalTarget::Project(ProjectId::from("p"))));
        tree.cancel_removal();
        assert!(tree.removals().confirmation().is_none(), "cancel drops it");
        tree.request_project_removal(ProjectId::from("p"), "Demo");
        let accepted = tree.accept_removal().map(|c| c.target);
        assert_eq!(accepted, Some(RemovalTarget::Project(ProjectId::from("p"))));
        assert!(tree.accept_removal().is_none(), "accepted once");
    }
}
