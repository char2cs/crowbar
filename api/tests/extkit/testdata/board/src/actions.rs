use crate::crowbar::extension::threads;
use crate::crowbar::extension::types::{ActionResult, Context, Error, FollowUp, NewThreadOpen};
use crate::codec::keys::{MODE_TASK, PARAM_NAME, PARAM_TITLE};
use crate::codec::wire::{done, param, quoted, require};
use crate::{attach, board, constrain, decorate, host, revision, secrets, stamp, survey, tasks};

const DEFAULT_TASK: &str = "Task";

pub fn run(id: &str, ctx: &Context, values: &str) -> Result<ActionResult, Error> {
    match id {
        "board.create" => create(ctx),
        "board.add-thread" => add_thread(ctx),
        "board.toggle-lock" => toggle_lock(ctx),
        "board.rename" => rename(ctx),
        "board.remove" | "board.archive-done" => remove(ctx),
        "board.reparent" => reparent(ctx),
        "board.submit" => submit(ctx),
        "board.attach-note" => attach::note(ctx, values),
        "board.open-note" => attach::open(),
        "board.complete" => complete(ctx),
        "board.cas" => revision::write(values),
        "board.revision" => revision::current(),
        "board.secret" => secrets::round_trip(values),
        "board.stamp" => stamp::take(),
        "board.survey" => survey::engine(ctx),
        "board.survey-owned" => survey::owned(ctx),
        "board.survey-stored" => survey::stored(),
        "board.survey-files" => host::files(ctx),
        "board.survey-network" => host::network(),
        "board.survey-program" => host::program(ctx),
        other => Err(Error::NotFound(other.to_string())),
    }
}

fn create(ctx: &Context) -> Result<ActionResult, Error> {
    let folder = board::create(ctx)?;
    done(quoted(&folder.id), Some(FollowUp::EnterFolder(folder.id)))
}

fn add_thread(ctx: &Context) -> Result<ActionResult, Error> {
    let title = param(ctx, PARAM_TITLE).unwrap_or_else(|| DEFAULT_TASK.to_string());
    let thread = tasks::open_thread(ctx, &title)?;
    tasks::add(ctx)?;
    done(quoted(&thread), Some(FollowUp::OpenThread(thread)))
}

fn toggle_lock(ctx: &Context) -> Result<ActionResult, Error> {
    let folder = require(ctx.folder_id.clone(), "folder")?;
    let key = require(ctx.folder_key.clone(), "folder")?;
    let locked = constrain::is_locked(&folder)?;
    if locked {
        constrain::unlock(&folder)?;
    } else {
        constrain::lock(&folder)?;
    }
    decorate::board(&folder, &key, tasks::count(&key)?)?;
    done(quoted(if locked { "unlocked" } else { "locked" }), None)
}

fn rename(ctx: &Context) -> Result<ActionResult, Error> {
    let name = require(param(ctx, PARAM_NAME), "name")?;
    let folder = board::rename(ctx, name)?;
    done(
        quoted(&folder.spec.style.label),
        Some(FollowUp::RevealFolder(folder.id)),
    )
}

fn remove(ctx: &Context) -> Result<ActionResult, Error> {
    board::remove(ctx)?;
    done(quoted("removed"), None)
}

fn reparent(ctx: &Context) -> Result<ActionResult, Error> {
    let thread = require(ctx.thread_id.clone(), "thread")?;
    let folder = require(ctx.folder_key.clone(), "folder")?;
    threads::move_(&thread, &folder, None, None)?;
    done(quoted(&thread), None)
}

fn submit(ctx: &Context) -> Result<ActionResult, Error> {
    let parent = require(ctx.folder_key.clone(), "folder")?;
    let open = NewThreadOpen {
        parent,
        mode: MODE_TASK.to_string(),
    };
    done(quoted(MODE_TASK), Some(FollowUp::OpenNewThread(open)))
}

fn complete(ctx: &Context) -> Result<ActionResult, Error> {
    let title = param(ctx, PARAM_TITLE).unwrap_or_else(|| DEFAULT_TASK.to_string());
    tasks::complete(&title)?;
    done(quoted(&title), None)
}
