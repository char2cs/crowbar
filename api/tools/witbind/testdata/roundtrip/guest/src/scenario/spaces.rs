use crate::check::{Outcome, check};
use crate::crowbar::extension::spaces;
use crate::fixture::space;

pub fn run() -> Outcome {
    check("spaces.get", spaces::get("space-1"), Ok(space::first()))?;
    check("spaces.list", spaces::list(), space::list())
}
