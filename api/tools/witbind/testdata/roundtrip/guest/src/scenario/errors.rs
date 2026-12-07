use crate::check::{Mismatch, Outcome, check};
use crate::crowbar::extension::secret;
use crate::fixture::error;

pub fn run() -> Outcome {
    for id in error::IDS {
        let want = error::for_id(id).ok_or(Mismatch("errors.fixture"))?;
        check("errors.variant", secret::get(id), Err(want))?;
    }
    Ok(())
}
