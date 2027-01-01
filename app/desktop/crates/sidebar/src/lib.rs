mod error;
mod explorer;
mod session;
#[cfg(feature = "fixtures")]
mod test_support;
mod view;

pub use error::Error;
pub use explorer::{
    CopyNote, DropSpot, FileAction, FileClipboard, FileDialog, FileDrop, FileEntry, FileKey,
    FileMove, FileProperties, FolderWrites, MenuScope, OpenAll, PendingFile, ShellAnswers,
    file_items, highlighted_name,
};
pub use session::{
    ActiveSpace, Activity, Attention, AvatarTint, ClipMode, Command, CurrentChat, ExtensionPanels,
    PanelContext, PanelEntry, Sink,
};
pub use session::{
    DropMode, Expansion, FileAccess, FileDensity, FileKind, FileRow, FileTreeFlag, FileTreeView,
    FileTreeViewSource, FilesSource, Focus, FolderIcon, FolderIcons, FolderPhase, FolderSource,
    Font, Host, HostChoice, HostId, HostKind, HostSpaces, HostState, HostTone, IconChoice,
    IconSource, IconTarget, IconTheme, IndentGuides, Intent, Mark, ModalClose, MoveTarget, Nesting,
    NewEntry, Notice, Operation, OperationId, OperationPhase, OverviewGesture, OverviewStance,
    OverviewStep, OwnerValues, PaneFocus, PathText, Place, Presence, Project, ProjectId,
    ProjectTree, Question, Reach, Requests, ReviewWait, Row, RowActions, RowId, RowKind,
    RunningAgent, ScopeSync, SlideDirection, Source, SpaceActions, SpaceFacts, SpaceIcon,
    SpaceList, SpaceOperation, SpaceSwipe, Stakes, SwipeSample, SwipeStep, Titling,
};
pub use session::{HitKind, HitTarget, SearchHit, SearchIndex, SearchSource, SearchSpace};
#[cfg(feature = "fixtures")]
pub use test_support::DemoShell;
pub use view::{
    Check, MenuContext, MenuEntry, RowVerb, off_tooltip, owner_discards_failure, row_menu,
    space_menu, whole_row_menu,
};
pub use view::{Confirmation, Deadline, RowTree};
pub use view::{
    DockSide, ExtensionPanel, KeyStep, Mode, Panel, PeekZone, Preferences, Presentation,
    ResizeDrag, ResizeKey, Resizing, Scope, Visibility,
};
pub use view::{
    DragArm, DropHint, DropModes, DropRefusal, EdgeScroll, Editing, FilesState, FolderTarget, Hold,
    RemovalKind, RemovalTray, Removals, Shown, Tree, TreeShape, VisibleRow, taken_title,
};
