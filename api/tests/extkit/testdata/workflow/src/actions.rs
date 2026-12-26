use crate::crowbar::extension::threads;
use crate::crowbar::extension::types::{ActionResult, Context, Error, FollowUp, NewThreadOpen};
use crate::codec::keys::{MODE_TASK, PARAM_NAME, PARAM_TITLE};
use crate::codec::wire::{done, param, quoted, require};
use crate::{attach, board, constrain, decorate, host, revision, secrets, stamp, survey, tasks};

const DEFAULT_TASK: &str = "Task";

pub fn run(id: &str, ctx: &Context, values: &str) -> Result<ActionResult, Error> {
    match id {
        "workflow.create" => create(ctx),
        "workflow.add-thread" => add_thread(ctx),
        "workflow.toggle-lock" => toggle_lock(ctx),
        "workflow.rename" => rename(ctx),
        "workflow.remove" | "workflow.archive-done" => remove(ctx),
        "workflow.reparent" => reparent(ctx),
        "workflow.submit" => submit(ctx),
        "workflow.attach-note" => attach::note(ctx, values),
        "workflow.open-note" => attach::open(),
        "workflow.complete" => complete(ctx),
        "workflow.cas" => revision::write(values),
        "workflow.revision" => revision::current(),
        "workflow.secret" => secrets::round_trip(values),
        "workflow.stamp" => stamp::take(),
        "workflow.survey" => survey::engine(ctx),
        "workflow.survey-owned" => survey::owned(ctx),
        "workflow.survey-stored" => survey::stored(),
        "workflow.survey-files" => host::files(ctx),
        "workflow.survey-network" => host::network(),
        "workflow.survey-program" => host::program(ctx),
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
