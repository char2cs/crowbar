use crate::check::{Outcome, check};
use crate::crowbar::extension::migration;

pub fn run() -> Outcome {
    let handoff = vec![("k".to_string(), vec![1, 2]), ("z".to_string(), Vec::new())];
    check("migration.handoff", migration::handoff(), Ok(handoff))
}
