use std::rc::Rc;

use sidebar::{ProjectId, RowId};

use crate::chrome::Rotation;

use crate::panels::{BySpace, FileList, Folds, ShownCache};

pub(crate) struct HeldLists {
    pub(crate) rotation: Rotation,
    pub(crate) files: Option<Rc<FileList>>,
    pub(crate) folds: Folds,
    pub(crate) arrivals: BySpace,
    pub(crate) revealing: Option<(ProjectId, RowId)>,
    pub(crate) shown: ShownCache,
}

impl HeldLists {
    pub(crate) fn new(rotation: Rotation) -> Self {
        Self {
            rotation,
            files: None,
            folds: Folds::default(),
            arrivals: BySpace::default(),
            revealing: None,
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
