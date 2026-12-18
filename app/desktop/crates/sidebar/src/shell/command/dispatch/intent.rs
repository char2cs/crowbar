use slotview::SpaceAction;

use crate::shell::chats::RowId;
use crate::shell::command::Command;
use crate::shell::command::ask::NewEntry;
use crate::shell::command::ask::Question;
use crate::shell::command::clip_mode::ClipMode;
use crate::shell::switcher::ProjectId;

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
