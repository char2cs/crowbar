pub(crate) mod operation;
pub(crate) mod skeleton_rows;
pub(crate) mod tree_foot;
mod tree_row;

pub(crate) use operation::removing_element;
pub(crate) use operation::{OperationRow, reason_lines, tree_reason_lines};
pub(crate) use tree_row::TreeRow;
