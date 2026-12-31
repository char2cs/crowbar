use std::rc::Rc;

use sidebar::{FileRow, FileTreeView};

pub(super) type Rows = Rc<[FileRow]>;

pub(super) struct Listed {
    pub(super) stamp: Option<u64>,
    pub(super) query: String,
    pub(super) view: FileTreeView,
    pub(super) rows: Rows,
}
