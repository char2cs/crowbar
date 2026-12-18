use serde_json::Value;

use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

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
