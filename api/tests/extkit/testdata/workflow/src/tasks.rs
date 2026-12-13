use crate::crowbar::extension::types::{Context, Error, ThreadSpec};
use crate::crowbar::extension::{calls, events, storage, threads};
use crate::decorate;
use crate::keys::{COUNTER, EVENT_CHANGED, MODE_TASK, TASKS_PREFIX, WAIT_TOPIC};
use crate::wire::{quoted, require, text};

pub fn next_number() -> Result<u64, Error> {
    let current = read_number(COUNTER)?.unwrap_or(0);
    storage::set(COUNTER, &(current + 1).to_string().into_bytes(), None)?;
    Ok(current + 1)
}

pub fn count(board: &str) -> Result<u64, Error> {
    Ok(read_number(&tasks_key(board))?.unwrap_or(0))
}

pub fn forget(board: &str) -> Result<(), Error> {
    storage::delete(&tasks_key(board), None)
}

fn tasks_key(board: &str) -> String {
    format!("{TASKS_PREFIX}{board}")
}

fn read_number(key: &str) -> Result<Option<u64>, Error> {
    let entry = storage::get(key)?;
    Ok(entry.and_then(|found| String::from_utf8(found.value).ok()?.parse().ok()))
}

pub fn add(ctx: &Context, title: &str) -> Result<u64, Error> {
    let board = require(ctx.folder_key.clone(), "folder")?;
    let key = tasks_key(&board);
    let total = count(&board)? + 1;
    storage::batch(&[storage::Op::Set((
        key,
        total.to_string().into_bytes(),
        None,
    ))])?;
    events::emit(
        EVENT_CHANGED,
        &format!("{{\"board\":{},\"tasks\":{total}}}", quoted(&board)),
    )?;
    if let Some(folder) = &ctx.folder_id {
        decorate::board(folder, &board, total)?;
    }
    complete(title)?;
    Ok(total)
}

pub fn open_thread(ctx: &Context, title: &str) -> Result<String, Error> {
    let board = require(ctx.folder_key.clone(), "folder")?;
    let id = threads::create(&ThreadSpec {
        space_id: ctx.space_id.clone(),
        folder: board,
        prompt: Some(format!("{MODE_TASK}: {title}")),
        provider: None,
    })?;
    decorate::thread(&id, title)?;
    Ok(id)
}

pub fn wait() -> String {
    calls::pending(
        crate::keys::WAIT_TIMEOUT_MS,
        &text(crate::keys::TIMEOUT_TEXT.to_string()),
        WAIT_TOPIC,
    )
}

pub fn complete(title: &str) -> Result<(), Error> {
    for id in calls::list(WAIT_TOPIC) {
        calls::complete(&id, &text(title.to_string()))?;
    }
    Ok(())
}
