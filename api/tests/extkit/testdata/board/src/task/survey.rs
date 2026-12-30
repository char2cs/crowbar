use crate::crowbar::extension::types::{ActionResult, Context, Error, Target, ThreadSpec, Tone};
use crate::crowbar::extension::{calls, decorations, folders, log, spaces, storage, threads};
use crate::codec::keys::{
    FACT_FOLDER, FACT_IGNORED, FACT_IGNORED_NOTE, ICON_BYTES, IGNORE_PATTERN, NOTE_PREFIX,
    POST_TEXT, SURFACE_CHIPS, SURVEY_BLOB, SURVEY_FACTS, SURVEY_FAILURE, SURVEY_STATUS, WAIT_TOPIC,
};
use crate::tasks;
use crate::codec::wire::{done, outcomes, report, require};

pub fn engine(ctx: &Context) -> Result<ActionResult, Error> {
    let folder = require(ctx.folder_key.clone(), "folder")?;
    let id = threads::create(&ThreadSpec {
        space_id: ctx.space_id.clone(),
        folder: folder.clone(),
        prompt: None,
        provider: None,
    })?;
    let target = Target::Thread(id.clone());
    let steps = vec![
        report(
            "spaces.list",
            spaces::list().first().map(|_| ()).ok_or(Error::Full),
        ),
        report("spaces.get", spaces::get(&ctx.space_id)),
        report("threads.get", threads::get(&id)),
        report("threads.post", threads::post(&id, POST_TEXT)),
        report("threads.move", threads::move_(&id, &folder, None, None)),
        format!(
            "decorations.get:{}",
            decorations::get(&target, SURFACE_CHIPS).len()
        ),
        report(
            "decorations.clear",
            decorations::clear(&target, SURFACE_CHIPS),
        ),
        report("threads.delete", threads::delete(&id)),
    ];
    done(outcomes(&steps), None)
}

pub fn owned(ctx: &Context) -> Result<ActionResult, Error> {
    let folder = require(ctx.folder_key.clone(), "folder")?;
    let steps = vec![
        report("folders.put-icon", folders::put_icon(ICON_BYTES)),
        report(
            "folders.set-ignore-patterns",
            folders::set_ignore_patterns(&ctx.space_id, &folder, &[IGNORE_PATTERN.to_string()]),
        ),
    ];
    log::status(&[(Tone::Muted, SURVEY_STATUS.to_string())]);
    log::facts(
        SURVEY_FACTS,
        &[
            fact(FACT_FOLDER, &folder, Tone::Neutral, None),
            fact(FACT_IGNORED, IGNORE_PATTERN, Tone::Muted, Some(FACT_IGNORED_NOTE)),
        ],
    );
    done(outcomes(&steps), None)
}

fn fact(label: &str, value: &str, tone: Tone, note: Option<&str>) -> log::Fact {
    log::Fact {
        label: label.to_string(),
        value: value.to_string(),
        tone,
        note: note.map(str::to_string),
    }
}

pub fn stored() -> Result<ActionResult, Error> {
    let key = format!("{NOTE_PREFIX}{SURVEY_BLOB}");
    let wait = tasks::wait();
    let steps = vec![
        report("storage.blob-put", storage::blob_put(&key, ICON_BYTES)),
        report("storage.blob-get", storage::blob_get(&key)),
        report("storage.blob-list", storage::blob_list(NOTE_PREFIX)),
        report("storage.blob-delete", storage::blob_delete(&key)),
        report("storage.list", storage::list(NOTE_PREFIX)),
        format!("calls.list:{}", calls::list(WAIT_TOPIC).len()),
        report("calls.fail", calls::fail(&wait, SURVEY_FAILURE)),
    ];
    done(outcomes(&steps), None)
}
