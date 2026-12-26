use crate::check::{Outcome, check};
use crate::crowbar::extension::decorations;
use crate::crowbar::extension::types::Target;
use crate::fixture::decoration;

pub fn run() -> Outcome {
    let file = Target::File(("a".into(), "b".into()));
    check(
        "decorations.set",
        decorations::set(&file, "surface", &decoration::all()),
        Ok(()),
    )?;
    check(
        "decorations.get",
        decorations::get(&Target::Panel("p".into()), "surface"),
        decoration::all(),
    )?;
    check(
        "decorations.clear",
        decorations::clear(&Target::Space("s".into()), "surface"),
        Ok(()),
    )
}
