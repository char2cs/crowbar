use crate::crowbar::extension::constraints;
use crate::crowbar::extension::types::{ConstrainedOp, Constraint, Effect, Error, Target};

const LOCK_REASON: &str = "Read-only: this board is locked";
const MOVE_ACTION: &str = "workflow.reparent";

pub fn lock(folder: &str) -> Result<(), Error> {
    let target = Target::Folder(folder.to_string());
    constraints::set(
        &target,
        &[
            Constraint {
                on: ConstrainedOp::Move,
                effect: Effect::Run,
                reason: LOCK_REASON.to_string(),
                then: Some(MOVE_ACTION.to_string()),
            },
            Constraint {
                on: ConstrainedOp::FileWrite,
                effect: Effect::Deny,
                reason: LOCK_REASON.to_string(),
                then: None,
            },
        ],
    )
}

pub fn unlock(folder: &str) -> Result<(), Error> {
    constraints::clear(&Target::Folder(folder.to_string()))
}
