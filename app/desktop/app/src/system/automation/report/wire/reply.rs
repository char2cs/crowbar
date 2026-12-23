use serde::Serialize;

use crate::system::automation::drive::outcome::Outcome;

#[derive(Debug, Serialize)]
pub(super) struct Reply {
    pub(super) id: u64,
    #[serde(flatten)]
    pub(super) outcome: Outcome,
}
