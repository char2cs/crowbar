use std::time::Instant;

use crate::model::sidebar::plan::Plan;

#[derive(Debug)]
pub(crate) struct Begun {
    pub(super) plan: Plan,
    pub(super) ticket: Option<u64>,
    pub(super) recovery: Option<Instant>,
}
