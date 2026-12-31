use std::path::PathBuf;
use std::rc::Rc;

use editorview::{ChatReads, DocumentSource};
use gpui::Entity;
use layout::Layout;
use panehost::PaneHost;
use ptysession::TerminalSessions;
use terminalview::ChatHosts;
use ui::ToastQueue;
use webview::ParentWindow;

use crate::workspace::file::folder_work::FolderWork;
use crate::workspace::part::choices::Choices;
use crate::workspace::part::folder::Folder;

pub type Reaches = Rc<dyn Fn(&str) -> bool>;

pub struct Parts {
    pub folder: Rc<dyn Folder>,
    pub work: Rc<dyn FolderWork>,
    pub documents: Rc<dyn DocumentSource>,
    pub reads: ChatReads,
    pub drafts: editor::Drafts,
    pub terminals: (TerminalSessions, ChatHosts),
    pub pages: (PaneHost, ParentWindow),
    pub is_online: Reaches,
    pub toasts: Entity<ToastQueue>,
    pub choices: Choices,
    pub shared: PathBuf,
    pub saved: Layout,
}

ui::opaque_debug!(Parts);
