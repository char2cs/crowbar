use crate::crowbar::extension::secret;
use crate::crowbar::extension::types::{ActionResult, Error};
use crate::codec::keys::{PARAM_VALUE, SECRET_NAME};
use crate::codec::wire::{done, quoted, require, string_field};

pub fn round_trip(values: &str) -> Result<ActionResult, Error> {
    let value = require(string_field(values, PARAM_VALUE), PARAM_VALUE)?;
    secret::set(SECRET_NAME, &value)?;
    let stored = secret::get(SECRET_NAME)?;
    secret::delete(SECRET_NAME)?;
    done(quoted(&require(stored, SECRET_NAME)?), None)
}
