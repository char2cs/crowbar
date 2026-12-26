use crate::check::{Outcome, check};
use crate::crowbar::extension::constraints;
use crate::crowbar::extension::types::Target;
use crate::fixture::constraint;

pub fn run() -> Outcome {
    check(
        "constraints.set",
        constraints::set(&Target::Thread("t".into()), &constraint::all()),
        Ok(()),
    )?;
    check(
        "constraints.clear",
        constraints::clear(&Target::Folder("f".into())),
        Ok(()),
    )
}
