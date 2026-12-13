use crate::crowbar::extension::folders;
use crate::crowbar::extension::types::{Context, Error};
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

fn thread_created(title: &str, ctx: &Context) -> Result<(), Error> {
    match &ctx.thread_id {
        Some(thread) => decorate::thread(thread, title),
        None => Ok(()),
    }
}

fn space_opened(ctx: &Context) -> Result<(), Error> {
    for folder in folders::list(&ctx.space_id)? {
        decorate::board(&folder.id, tasks::count(&folder.spec.key)?)?;
    }
    Ok(())
}
