use crate::check::{Outcome, check};
use crate::crowbar::extension::events;

pub fn run() -> Outcome {
    check("events.emit", events::emit("name", "{}"), Ok(()))
}
