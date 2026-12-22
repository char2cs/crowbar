use slotview::SpaceAction;

use crate::session::chats::RowId;
use crate::session::command::Command;
use crate::session::command::ask::NewEntry;
use crate::session::command::ask::Question;
use crate::session::command::clip_mode::ClipMode;
use crate::session::switcher::ProjectId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Intent {
    HideSidebar,
    StartRename(RowId),
    RequestRemoval(RowId),
    RequestProjectRemoval(ProjectId),
    RenameSpace(ProjectId),
    ChangeSpaceIcon(ProjectId),
    OwnerActionIn(ProjectId, Box<SpaceAction>),
    NewFolderIn(ProjectId),
    Keep(RowId),
    ToggleFold(RowId),
    StartCreateSpace,
    StartFileRename(String),
    StartFileCreate { dir: String, entry: NewEntry },
    RequestFileDelete { path: String, is_dir: bool },
    ShowProperties(String),
    StageFile { path: String, mode: ClipMode },
    PasteFiles { dir: String },
    SelectFile(String),
    ToggleChangedFold(String),
    Ask(Question),
    Send(Command),
}
