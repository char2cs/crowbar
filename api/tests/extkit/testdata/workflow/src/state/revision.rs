use crate::crowbar::extension::storage;
use crate::crowbar::extension::types::{ActionResult, Error};
use crate::codec::keys::{CAS_KEY, PARAM_IF_REVISION, PARAM_VALUE};
use crate::codec::wire::{done, number_field, require, string_field};

pub fn write(values: &str) -> Result<ActionResult, Error> {
    let expected = require(number_field(values, PARAM_IF_REVISION), PARAM_IF_REVISION)?;
    let value = require(string_field(values, PARAM_VALUE), PARAM_VALUE)?;
    let revision = storage::set(CAS_KEY, value.as_bytes(), Some(expected))?;
    done(revision.to_string(), None)
}

pub fn current() -> Result<ActionResult, Error> {
    let revision = storage::get(CAS_KEY)?.map_or(0, |entry| entry.revision);
    done(revision.to_string(), None)
}
