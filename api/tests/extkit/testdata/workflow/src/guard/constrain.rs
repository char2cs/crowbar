use crate::crowbar::extension::types::{ConstrainedOp, Constraint, Effect, Error, Target};
use crate::crowbar::extension::{constraints, storage};
use crate::codec::keys::{LOCK_MARKER, LOCK_PREFIX};

const LOCK_REASON: &str = "Read-only: this board is locked";
const MOVE_ACTION: &str = "workflow.reparent";

fn lock_key(folder: &str) -> String {
    format!("{LOCK_PREFIX}{folder}")
}

pub fn is_locked(folder: &str) -> Result<bool, Error> {
    Ok(storage::get(&lock_key(folder))?.is_some())
}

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
    )?;
    storage::set(&lock_key(folder), LOCK_MARKER, None)?;
    Ok(())
}

pub fn unlock(folder: &str) -> Result<(), Error> {
    constraints::clear(&Target::Folder(folder.to_string()))?;
    storage::delete(&lock_key(folder), None)
}
