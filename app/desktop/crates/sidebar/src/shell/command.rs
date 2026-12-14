mod clip_mode;
mod folder_icon;
mod folder_icons;
mod icon_choice;
mod icon_source;
mod intent;
mod modal_close;
mod new_entry;
mod owner_values;
mod question;
mod row_actions;
mod sink;
mod space_actions;
mod stakes;

pub use clip_mode::ClipMode;
pub use folder_icon::FolderIcon;
pub use folder_icons::FolderIcons;
pub use icon_choice::IconChoice;
pub use icon_source::IconSource;
pub use intent::Intent;
pub use modal_close::ModalClose;
pub use new_entry::NewEntry;
pub use owner_values::OwnerValues;
pub use question::Question;
pub use row_actions::RowActions;
pub use sink::Sink;
pub use space_actions::SpaceActions;
pub use stakes::Stakes;

use crate::frame::DockSide;
use crate::shell::chats::DropMode;
use crate::shell::chats::RowId;
use crate::shell::daemons::HostId;
use crate::shell::git::AfterMerge;
use crate::shell::git::MergeStrategy;
use crate::shell::listing::FileTreeFlag;
use crate::shell::switcher::ProjectId;
use crate::shell::switcher::SpaceIcon;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Command {
    OpenSettings,
    EditTheme,
    ReopenClosedTab,
    SetSidebarSide(DockSide),
    OpenHostSettings(HostId),
    SelectHost(HostId),
    AddHost,
    RetryHost(HostId),
    SelectProject(ProjectId),
    CreateSpace {
        name: String,
        folder: String,
        host: HostId,
    },
    ChooseSpaceFolder(HostId),
    DeleteProject(ProjectId),
    RenameProject {
        project: ProjectId,
        name: String,
    },
    RetryChats(ProjectId),
    OpenRow(RowId),
    Rename {
        row: RowId,
        name: String,
    },
    CommitRemoval(RowId),
    NewThread(ProjectId),
    NewChat(ProjectId),
    NewTerminalThread(ProjectId),
    ComposeThread(ProjectId),
    Thread(RowId),
    CreateFolder(Option<RowId>),
    OwnerAction {
        space: ProjectId,
        folder: Option<RowId>,
        extension: String,
        action: String,
        values: Box<OwnerValues>,
    },
    Lock(RowId),
    Unlock(RowId),
    Detach(RowId),
    Retry(RowId),
    RunRowAction {
        row: RowId,
        extension: String,
        action: String,
    },
    RunHeldRowAction {
        row: RowId,
        extension: String,
        action: String,
    },
    CloseModal(Box<ModalClose>),
    Dismiss(RowId),
    MoveTo {
        row: RowId,
        target: RowId,
    },
    CancelMove(RowId),
    Drop {
        row: RowId,
        target: RowId,
        mode: DropMode,
    },
    OpenFile(String),
    PreviewFile(String),
    OpenReview {
        path: String,
    },
    SetFilesViewed {
        files: Vec<(String, Option<String>)>,
    },
    RevealFile {
        path: String,
    },
    ToggleDirectory(String),
    CreateFile {
        path: String,
    },
    CreateDirectory {
        path: String,
    },
    DuplicateFile {
        path: String,
    },
    RenameFile {
        path: String,
        new_path: String,
    },
    MoveFile {
        path: String,
        new_path: String,
    },
    DeleteFile {
        path: String,
    },
    CopyFile {
        path: String,
        destination: String,
    },
    RemoveFolderFromWorkspace {
        path: String,
    },
    CopyFileContent {
        path: String,
    },
    RefreshDirectory {
        path: String,
    },
    OpenAllFiles {
        path: String,
    },
    CollapseDirectory {
        path: String,
    },
    OpenTerminalAt {
        path: String,
    },
    UploadFile {
        path: String,
    },
    UploadPaths {
        path: String,
        files: Vec<std::path::PathBuf>,
    },
    GenerateImage {
        path: String,
    },
    CreateSpaceWithIcon {
        name: String,
        folder: String,
        host: HostId,
        icon: SpaceIcon,
    },
    SetSpaceIcon {
        project: ProjectId,
        icon: SpaceIcon,
    },
    SetMergeStrategy(MergeStrategy),
    Merge {
        after: AfterMerge,
    },
    StopAndMerge,
    CommitChanges {
        message: String,
        paths: Vec<String>,
    },
    KillAgent(RowId),
    SetFileTreeFlag {
        flag: FileTreeFlag,
        on: bool,
    },
    CreateEnvTemplate {
        path: String,
        target: String,
    },
}
