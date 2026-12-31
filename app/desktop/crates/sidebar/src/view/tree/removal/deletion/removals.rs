use std::time::Instant;

use crate::session::Command;
use crate::session::ProjectId;
use crate::session::Row;
use crate::session::RowId;
use crate::session::RowKind;
use crate::view::tree::removal::deletion::confirmation::Confirmation;
use crate::view::tree::removal::deletion::removal_kind::RemovalKind;
use crate::view::tree::removal::deletion::tray::removal_tray::RemovalTray;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct Removals {
    pub(super) tray: RemovalTray,
    pub(super) confirmation: Option<Confirmation>,
}

impl Removals {
    pub fn tray(&self) -> &RemovalTray {
        &self.tray
    }

    pub fn confirmation(&self) -> Option<&Confirmation> {
        self.confirmation.as_ref()
    }

    pub(crate) fn request(
        &mut self,
        row: &Row,
        now: Instant,
    ) {
        self.tray.hold(
            row.id.clone(),
            (removal_kind(row), row.shown_label().to_owned()),
            now,
        );
    }

    pub(crate) fn request_project(
        &mut self,
        project: ProjectId,
        label: &str,
    ) {
        self.confirmation = Some(Confirmation {
            project,
            kind: RemovalKind::Project,
            label: label.to_owned(),
        });
    }

    pub(crate) fn keep(
        &mut self,
        row: &RowId,
    ) {
        self.tray.keep(row);
    }

    pub(crate) fn cancel(&mut self) {
        self.confirmation = None;
    }

    pub(crate) fn accept(&mut self) -> Option<Confirmation> {
        self.confirmation.take()
    }

    pub(crate) fn take_due(
        &mut self,
        now: Instant,
    ) -> Vec<(RowId, Command)> {
        self.tray.take_due(now)
    }

    pub(crate) fn release_gone(
        &mut self,
        exists: impl Fn(&RowId) -> bool,
    ) {
        self.tray.release_gone(exists);
    }
}

fn removal_kind(row: &Row) -> RemovalKind {
    match row.kind {
        RowKind::Folder => RemovalKind::Folder,
        RowKind::Chat => RemovalKind::Chat,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::session::{Operation, OperationPhase};

    #[test]
    fn every_row_kind_may_be_removed_without_asking() {
        for kind in [RowKind::Chat, RowKind::Folder] {
            let row = Row::new("r", kind, 1, "row");
            let mut removals = Removals::default();
            removals.request(&row, Instant::now());
            assert!(removals.tray().get(&row.id).is_some(), "{kind:?} held");
            assert!(removals.confirmation().is_none(), "{kind:?} asks");
        }
    }

    #[test]
    fn a_held_row_is_named_as_it_was_drawn() {
        let mut row = Row::new("r", RowKind::Chat, 1, "New thread");
        let phase = OperationPhase::Failed {
            reason: "no".into(),
        };
        row.operation = Some(Operation {
            label: "feature".into(),
            phase,
            id: None,
            detail: None,
            dismissible: true,
        });
        let mut removals = Removals::default();
        removals.request(&row, Instant::now());
        let held = removals.tray().get(&row.id).map(|hold| hold.label.as_str());
        assert_eq!(held, Some("feature"));
    }
}
