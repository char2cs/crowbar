use crate::check::{Outcome, check};
use crate::crowbar::extension::folders;
use crate::fixture::folder;

const EXPECTED_REV: u64 = 1 << 40;

pub fn run() -> Outcome {
    check(
        "folders.upsert",
        folders::upsert(&folder::spec(), Some(EXPECTED_REV)),
        Ok(folder::busy()),
    )?;
    check("folders.remove", folders::remove("space-1", "fk"), Ok(()))?;
    check("folders.list", folders::list("space-1"), Ok(folder::list()))?;
    check(
        "folders.allocate-path",
        folders::allocate_path("space-1", "hint"),
        Ok("/alloc".to_string()),
    )?;
    check(
        "folders.put-icon",
        folders::put_icon(&[1, 2, 255]),
        Ok("icon-1".to_string()),
    )?;
    check(
        "folders.set-ignore-patterns",
        folders::set_ignore_patterns("space-1", "fk", &["a".to_string(), "b/*".to_string()]),
        Ok(()),
    )
}
