mod error;
mod explorer;
mod frame;
mod shell;
#[cfg(feature = "fixtures")]
mod test_support;
mod tree;

pub use error::Error;
pub use explorer::{
    CopyNote, DropSpot, FileAction, FileClipboard, FileDialog, FileDrop, FileKey, FileMove,
    FileProperties, MenuScope, ShellAnswers,
};
pub use frame::{
    DockSide, ExtensionPanel, KeyStep, Mode, Panel, PeekZone, Preferences, Presentation,
    ResizeDrag, ResizeKey, Resizing, Visibility,
};
pub use shell::{
    ActiveSpace, Activity, AfterMerge, AvatarTint, ChangedFile, ChangedRow, Changes, ChangesSource,
    ClipMode, Command, CurrentChat, ExtensionPanels, PanelContext, PanelEntry, Sink,
};
pub use shell::{
    DropMode, Expansion, FileAccess, FileDensity, FileKind, FileRow, FileTreeFlag, FileTreeView,
    FileTreeViewSource, FilesSource, Focus, FolderIcon, FolderIcons, FolderPhase, FolderSource,
    Font, GitStatus, Host, HostChoice, HostId, HostKind, HostSpaces, HostState, HostTone,
    IconChoice, IconSource, IconTarget, IconTheme, IndentGuides, Intent, Lock, Mark, MergeBox,
    MergeFacts, MergeStrategy, MergeWork, ModalClose, MoveTarget, Nesting, NewEntry, Notice,
    Operation, OperationPhase, OverviewGesture, OverviewStance, OverviewStep, OwnerValues,
    PaneFocus, PathText, Presence, Project, ProjectId, ProjectTree, Question, Reach, Requests,
    ReviewWait, Row, RowActions, RowId, RowKind, RunningAgent, ScopeSync, SlideDirection, Source,
    SpaceActions, SpaceFacts, SpaceIcon, SpaceList, SpaceSwipe, Stakes, SwipeSample, SwipeStep,
    Titling, Uncommitted, Workspace, WorkspaceStatus, Worktree,
};
pub use shell::{HitKind, HitTarget, SearchHit, SearchIndex, SearchSource, SearchSpace};
#[cfg(feature = "fixtures")]
pub use test_support::DemoShell;
pub use tree::{Confirmation, Deadline, RowTree};
pub use tree::{
    DragArm, DropModes, EdgeScroll, Editing, FilesState, FolderTarget, Hold, MenuContext,
    RemovalKind, RemovalTarget, RemovalTray, Removals, Shown, Tree, TreeShape, VisibleRow,
};
