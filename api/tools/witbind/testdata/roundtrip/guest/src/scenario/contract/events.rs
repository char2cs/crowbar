use crate::check::{Outcome, check};
use crate::crowbar::extension::events;

pub fn run() -> Outcome {
    check("events.emit", events::emit("name", "{}"), Ok(()))?;
    check(
        "events.spread",
        events::spread("name", "space-1", &["fk".to_string(), "fl".to_string()]),
        Ok(()),
    )
}
