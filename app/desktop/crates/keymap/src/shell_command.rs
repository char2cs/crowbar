mod command_entry;
mod project_slot;
mod table;

pub(crate) use project_slot::project_bindings;
pub use project_slot::{project_slot_of_command, project_slot_of_stroke};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, PartialOrd, Ord)]
pub enum ShellCommand {
    NewTab,
    NewChat,
    NewChatTerminal,
    CloseTab,
    ReopenClosedTab,
    NewTerminal,
    NewBrowser,
    NewFile,
    OpenFile,
    ToggleConsole,
    FocusPaneLeft,
    FocusPaneRight,
    FocusPaneUp,
    FocusPaneDown,
    ToggleEditor,
    ToggleSidebar,
    SidebarChats,
    SidebarFiles,
    OpenLog,
    ExportDiagnostics,
    ZoomChatIn,
    ZoomChatOut,
    ZoomChatReset,
    SaveAll,
    DismissNewThread,
    PickElement,
}
