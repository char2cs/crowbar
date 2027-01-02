mod ask;
mod clip_mode;
mod dispatch;
mod icon;
mod owner_values;

pub use ask::ModalClose;
pub use ask::NewEntry;
pub use ask::Question;
pub use ask::Stakes;
pub use clip_mode::ClipMode;
pub use dispatch::Intent;
pub use dispatch::RowActions;
pub use dispatch::Sink;
pub use dispatch::SpaceActions;
pub use icon::{FolderIcon, FolderIcons, IconChoice, IconSource};
pub use owner_values::OwnerValues;

use crate::session::chats::DropMode;
use crate::session::chats::OperationId;
use crate::session::chats::RowId;
use crate::session::daemons::HostId;
use crate::session::lookup::FileTreeFlag;
use crate::session::switcher::ProjectId;
use crate::session::switcher::SpaceIcon;
use crate::view::DockSide;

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
    RetryOperation(OperationId),
    CancelOperation(OperationId),
    OpenRow(RowId),
    EnterFolder(RowId),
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
    CreateNamedFolder {
        space: ProjectId,
        within: Option<RowId>,
        name: String,
    },
    OwnerAction {
        space: ProjectId,
        folder: Option<RowId>,
        extension: String,
        action: String,
        values: Box<OwnerValues>,
    },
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
    CreateThemedSpace {
        name: String,
        folder: String,
        host: HostId,
        theme: String,
    },
    SetSpaceTheme {
        project: ProjectId,
        theme: String,
    },
    SetSpaceIcon {
        project: ProjectId,
        icon: SpaceIcon,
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
