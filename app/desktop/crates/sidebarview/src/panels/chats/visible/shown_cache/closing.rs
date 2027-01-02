use std::collections::HashSet;

use sidebar::RowId;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub(crate) struct Closing {
    pub(crate) folds: HashSet<RowId>,
    pub(crate) rows: HashSet<RowId>,
}
