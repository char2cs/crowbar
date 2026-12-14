use sidebar::{Command, RowId};

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Closing {
    Restore(RowId),
    Post(Command),
}
