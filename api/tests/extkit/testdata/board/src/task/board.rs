use crate::crowbar::extension::folders;
use crate::crowbar::extension::log::{self, Level};
use crate::crowbar::extension::operations::{self, Outcome};
use crate::crowbar::extension::types::{
    Context, Error, Folder, FolderSpec, FolderState, Font, Style, TitleFrom,
};
use crate::codec::keys::{BOARD_PREFIX, DEFAULT_NAME, ICON_BOARD, PARAM_NAME, VIEW_BOARD};
use crate::codec::wire::{describe, param, require};
use crate::{constrain, decorate, tasks};

const OPERATION_KIND: &str = "board.create-board";
const PATH_HINT: &str = "board";
const PROGRESS_HALF: u8 = 50;
const PROGRESS_TEXT: &str = "Allocating the board";
const CANCELLED_TEXT: &str = "cancelled";

pub fn create(ctx: &Context) -> Result<Folder, Error> {
    let operation = operations::start(OPERATION_KIND, OPERATION_KIND, None, None)?;
    log::write(Level::Info, &format!("{OPERATION_KIND} {}", operation.id()));
    operation.progress(Some(PROGRESS_HALF), PROGRESS_TEXT);
    if operation.cancelled() {
        operation.finish(&Outcome::Failed(CANCELLED_TEXT.to_string()))?;
        return Err(Error::Cancelled);
    }
    match build(ctx) {
        Ok(folder) => {
            operation.finish(&Outcome::Succeeded(Some(folder.id.clone())))?;
            Ok(folder)
        }
        Err(error) => {
            operation.finish(&Outcome::Failed(describe(&error)))?;
            Err(error)
        }
    }
}

fn build(ctx: &Context) -> Result<Folder, Error> {
    let number = tasks::next_number()?;
    let name = param(ctx, PARAM_NAME).unwrap_or_else(|| DEFAULT_NAME.to_string());
    let _ = folders::allocate_path(&ctx.space_id, PATH_HINT)?;
    let path = String::new();
    let folder = folders::upsert(&spec(ctx, number, name, path), None)?;
    constrain::lock(&folder.id)?;
    decorate::board(&folder.id, &folder.spec.key, 0)?;
    Ok(folder)
}

fn spec(ctx: &Context, number: u64, label: String, path: String) -> FolderSpec {
    FolderSpec {
        space_id: ctx.space_id.clone(),
        key: format!("{BOARD_PREFIX}{number}"),
        parent: None,
        path: Some(path),
        style: Style {
            icon: ICON_BOARD.to_string(),
            font: Font::Heading,
            label,
            subtext: None,
            title_from: TitleFrom::Label,
            view: Some(VIEW_BOARD.to_string()),
        },
        state: FolderState::Ready,
        for_thread: None,
    }
}

pub fn rename(ctx: &Context, label: String) -> Result<Folder, Error> {
    let key = require(ctx.folder_key.clone(), "folder")?;
    let current = folders::list(&ctx.space_id)?
        .into_iter()
        .find(|folder| folder.spec.key == key);
    let mut folder = require(current, "folder")?;
    folder.spec.style.label = label;
    folders::upsert(&folder.spec, Some(folder.rev))
}

pub fn remove(ctx: &Context) -> Result<(), Error> {
    let key = require(ctx.folder_key.clone(), "folder")?;
    let folder = require(ctx.folder_id.clone(), "folder")?;
    constrain::unlock(&folder)?;
    tasks::forget(&key)?;
    folders::remove(&ctx.space_id, &key)
}
