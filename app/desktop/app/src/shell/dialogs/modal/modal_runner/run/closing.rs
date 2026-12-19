use sidebar::{Command, RowId};

use crate::shell::dialogs::modal::modal_runner::Then;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Closing {
    Restore(RowId),
    Post {
        command: Command,
        then: Option<Then>,
    },
}
