use std::rc::Rc;

use crate::slot_look::Rotation;

use crate::panels::{FileList, Folds, ShownCache};

pub(crate) struct HeldLists {
    pub(crate) rotation: Rotation,
    pub(crate) files: Option<Rc<FileList>>,
    pub(crate) folds: Folds,
    pub(crate) shown: ShownCache,
}

impl HeldLists {
    pub(crate) fn new(rotation: Rotation) -> Self {
        Self {
            rotation,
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
        assert!(held.files.is_none());
    }
}
