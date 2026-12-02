use std::rc::Rc;

use crate::panels::{ChangeList, FileList, Folds, ShownCache};

#[derive(Default)]
pub(crate) struct HeldLists {
    pub(crate) changes: Option<Rc<ChangeList>>,
    pub(crate) files: Option<Rc<FileList>>,
    pub(crate) folds: Folds,
    pub(crate) shown: ShownCache,
}
