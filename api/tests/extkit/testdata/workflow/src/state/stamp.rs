use crate::crowbar::extension::storage;
use crate::crowbar::extension::types::{ActionResult, Error};
use crate::codec::keys::STAMP_KEY;
use crate::wasi::clocks::wall_clock;
use crate::wasi::random::random;
use crate::codec::wire::done;

pub fn take() -> Result<ActionResult, Error> {
    let seconds = wall_clock::now().seconds;
    let nonce = random::get_random_u64();
    let record = format!("{{\"seconds\":{seconds},\"nonce\":{nonce}}}");
    storage::set(STAMP_KEY, record.as_bytes(), None)?;
    done(record, None)
}
