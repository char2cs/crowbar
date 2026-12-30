use crate::crowbar::extension::{events, folders};
use crate::crowbar::extension::types::{Context, Error};
use crate::codec::wire::string_field;
use crate::{decorate, tasks};

const EVENT_THREAD_CREATED: &str = "thread.created";
const EVENT_SPACE_OPENED: &str = "space.opened";
const EVENT_FS_CHANGED: &str = "fs.changed";

pub fn on_event(name: &str, payload: &str, ctx: &Context) -> Result<(), Error> {
    match name {
        EVENT_THREAD_CREATED => thread_created(payload, ctx),
        EVENT_SPACE_OPENED => space_opened(ctx),
        EVENT_FS_CHANGED => board_changed(ctx),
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
    let boards: Vec<String> = folders::list(&ctx.space_id)?
        .into_iter()
        .map(|folder| folder.spec.key)
        .collect();
    events::spread(EVENT_FS_CHANGED, &ctx.space_id, &boards)
}

fn board_changed(ctx: &Context) -> Result<(), Error> {
    match (&ctx.folder_id, &ctx.folder_key) {
        (Some(folder), Some(key)) => decorate::board(folder, key, tasks::count(key)?),
        _ => Ok(()),
    }
}
