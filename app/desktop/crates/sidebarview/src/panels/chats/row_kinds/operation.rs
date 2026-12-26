mod failure_buttons;
pub(crate) mod notice_row;
mod operation_row;
mod reason;
mod removing_row;
pub(crate) mod space_operation_row;

pub(crate) use operation_row::{OperationRow, explained_failure, under_heading};
pub(crate) use reason::{ReasonFit, ReasonLines};
pub(crate) use removing_row::removing_element;
