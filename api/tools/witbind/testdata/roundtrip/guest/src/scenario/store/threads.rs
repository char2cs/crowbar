use crate::check::{Outcome, check};
use crate::crowbar::extension::threads;
use crate::fixture::thread;

pub fn run() -> Outcome {
    check(
        "threads.create",
        threads::create(&thread::spec()),
        Ok("t1".to_string()),
    )?;
    check("threads.list", threads::list("fk"), Ok(thread::list()))?;
    check(
        "threads.move",
        threads::move_("t1", "fk", Some("prep"), Some("{}")),
        Ok(()),
    )?;
    check("threads.get", threads::get("t1"), Ok(thread::first()))?;
    check("threads.post", threads::post("t1", "hi"), Ok(()))?;
    check("threads.delete", threads::delete("t1"), Ok(()))
}
