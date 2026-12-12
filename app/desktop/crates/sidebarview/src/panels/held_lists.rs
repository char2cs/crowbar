use std::rc::Rc;

use slotview::Rotation;

use crate::panels::{ChangeList, FileList, Folds, ShownCache};

pub(crate) struct HeldLists {
    pub(crate) rotation: Rotation,
    pub(crate) changes: Option<Rc<ChangeList>>,
    pub(crate) files: Option<Rc<FileList>>,
    pub(crate) folds: Folds,
    pub(crate) shown: ShownCache,
}

impl HeldLists {
    pub(crate) fn new(rotation: Rotation) -> Self {
        Self {
            rotation,
            changes: None,
            files: None,
            folds: Folds::default(),
            shown: ShownCache::default(),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use super::*;

    #[test]
    fn held_lists_start_with_nothing_cached() {
        let held = HeldLists::new(Rotation::new(Instant::now()));
        assert!(held.changes.is_none());
        assert!(held.files.is_none());
    }
}
