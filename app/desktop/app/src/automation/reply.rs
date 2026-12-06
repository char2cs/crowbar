use serde::Serialize;

use crate::automation::outcome::Outcome;

#[derive(Debug, Serialize)]
pub(crate) struct Reply {
    pub(crate) id: u64,
    #[serde(flatten)]
    pub(crate) outcome: Outcome,
}
