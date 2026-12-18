use serde_json::Value;

use crate::extensions::lifecycle::desired::Desired;
use crate::extensions::lifecycle::run_state::RunState;
use crate::extensions::permissions::grant_state::GrantState;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Undo {
    Desired {
        id: String,
        prior: Desired,
    },
    Run {
        id: String,
        prior: RunState,
    },
    Grant {
        extension: String,
        capability: String,
        prior: GrantState,
    },
    Setting {
        key: String,
        space: Option<String>,
        prior: Option<Value>,
    },
}
