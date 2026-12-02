use std::collections::BTreeSet;
use std::rc::Rc;

use sidebar::{ChangedRow, Changes};

use super::change_key::ChangeKey;
use crate::sidebar::Sidebar;

pub(crate) struct ChangeList {
    key: Option<ChangeKey>,
    pub(crate) branch: String,
    pub(crate) parent: Option<String>,
    pub(crate) error: Option<String>,
    pub(crate) count: usize,
    pub(crate) rows: Vec<ChangedRow>,
    pub(crate) depths: Vec<u8>,
}

impl ChangeList {
    fn of(
        changes: Changes,
        key: Option<ChangeKey>,
        folds: &BTreeSet<String>,
    ) -> Self {
        let rows = changes.rows(folds);
        Self {
            key,
            depths: rows.iter().map(ChangedRow::depth).collect(),
            rows,
            count: changes.files.len(),
            branch: changes.branch,
            parent: changes.parent,
            error: changes.error,
        }
    }
}

impl Sidebar {
    pub(crate) fn change_list(&mut self) -> Rc<ChangeList> {
        let versions = self.data.changes_stamp().zip(self.data.revision());
        let folds = self.tree.files().changed_folds();
        let held = self.lists.changes.as_ref().filter(|held| {
            held.key
                .as_ref()
                .zip(versions)
                .is_some_and(|(key, versions)| key.is_for(versions, folds))
        });
        if let Some(held) = held {
            return Rc::clone(held);
        }
        let key = versions.map(|(stamp, revision)| ChangeKey {
            stamp,
            revision,
            folds: folds.clone(),
        });
        let list = Rc::new(ChangeList::of(self.data.changes(), key, folds));
        self.lists.changes = Some(Rc::clone(&list));
        list
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use crate::test_support::prelude::*;

    #[gpui::test]
    fn the_list_is_rebuilt_only_when_its_versions_change(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference().with_changed_files(3));
        recorder.at_changes_stamp(1);
        recorder.at_revision(1);
        let held = sidebar.update(cx, |this, _| this.change_list());
        let again = sidebar.update(cx, |this, _| this.change_list());
        assert!(Rc::ptr_eq(&held, &again), "the same versions");
        recorder.at_changes_stamp(2);
        let fresh = sidebar.update(cx, |this, _| this.change_list());
        assert!(!Rc::ptr_eq(&held, &fresh), "a new stamp");
        assert_eq!(fresh.count, 3);
        assert_eq!(fresh.depths.len(), fresh.rows.len());
    }
}
