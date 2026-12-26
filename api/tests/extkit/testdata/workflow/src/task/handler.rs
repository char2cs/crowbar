use crate::crowbar::extension::folders;
use crate::crowbar::extension::types::{Context, Error};
use crate::codec::wire::string_field;
use crate::{decorate, tasks};

const EVENT_THREAD_CREATED: &str = "thread.created";
const EVENT_SPACE_OPENED: &str = "space.opened";

pub fn on_event(name: &str, payload: &str, ctx: &Context) -> Result<(), Error> {
    match name {
        EVENT_THREAD_CREATED => thread_created(payload, ctx),
        EVENT_SPACE_OPENED => space_opened(ctx),
        _ => Ok(()),
    }
}

fn thread_created(payload: &str, ctx: &Context) -> Result<(), Error> {
    match (&ctx.thread_id, string_field(payload, "title")) {
        (Some(thread), Some(title)) => decorate::thread(thread, &title),
        _ => Ok(()),
    }
}

fn space_opened(ctx: &Context) -> Result<(), Error> {
    for folder in folders::list(&ctx.space_id)? {
        decorate::board(
            &folder.id,
            &folder.spec.key,
            tasks::count(&folder.spec.key)?,
        )?;
    }
    Ok(())
}
