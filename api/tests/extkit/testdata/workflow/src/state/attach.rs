use crate::crowbar::extension::storage;
use crate::crowbar::extension::types::{ActionResult, Context, Error, FollowUp};
use crate::codec::keys::{NOTE_PREFIX, NOTE_TYPE, VIEW_BOARD};
use crate::codec::wire::{done, quoted};

pub fn note(ctx: &Context, values: &str) -> Result<ActionResult, Error> {
    let key = format!("{NOTE_PREFIX}{}", ctx.trace_id);
    storage::blob_put(&key, values.as_bytes())?;
    done(
        quoted(&key),
        Some(FollowUp::Attach((NOTE_TYPE.to_string(), key))),
    )
}

pub fn open() -> Result<ActionResult, Error> {
    done(
        quoted(VIEW_BOARD),
        Some(FollowUp::OpenIdeTab((VIEW_BOARD.to_string(), Vec::new()))),
    )
}
