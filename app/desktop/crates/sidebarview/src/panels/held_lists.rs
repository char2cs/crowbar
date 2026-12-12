use std::rc::Rc;

use crate::panels::{FileList, Folds, ShownCache};

#[derive(Default)]
pub(crate) struct HeldLists {
    pub(crate) files: Option<Rc<FileList>>,
    pub(crate) folds: Folds,
    pub(crate) shown: ShownCache,
}
