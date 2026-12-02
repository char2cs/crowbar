use std::collections::BTreeSet;
use std::rc::Rc;

use sidebar::{ChangedRow, Changes};

use crate::sidebar::Sidebar;

#[derive(Debug, PartialEq, Eq)]
struct Key {
    stamp: u64,
    revision: u64,
    folds: BTreeSet<String>,
}

pub(crate) struct ChangeList {
    key: Option<Key>,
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
        key: Option<Key>,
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

    fn is_for(
        &self,
        (stamp, revision): (u64, u64),
        folds: &BTreeSet<String>,
    ) -> bool {
        let Some(key) = &self.key else {
            return false;
        };
        (key.stamp, key.revision) == (stamp, revision) && &key.folds == folds
    }
}

impl Sidebar {
    pub(crate) fn change_list(&mut self) -> Rc<ChangeList> {
        let versions = self.data.changes_stamp().zip(self.data.revision());
        let folds = self.tree.files().changed_folds();
        let held = self
            .lists
            .changes
            .as_ref()
            .filter(|held| versions.is_some_and(|versions| held.is_for(versions, folds)));
        if let Some(held) = held {
            return Rc::clone(held);
        }
        let key = versions.map(|(stamp, revision)| Key {
            stamp,
            revision,
            folds: folds.clone(),
        });
        let list = Rc::new(ChangeList::of(self.data.changes(), key, folds));
        self.lists.changes = Some(Rc::clone(&list));
        list
    }
}
