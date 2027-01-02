use std::cell::{Cell, RefCell};
use std::collections::BTreeSet;

use sidebar::{
    Expansion, ExtensionPanels, FileAccess, FileKind, FileRow, FileTreeView, FileTreeViewSource,
    FilesSource, FolderPhase, FolderSource, MoveTarget, PanelContext, PanelEntry, RowActions,
    RowId,
};
use slotview::{Badge, Tone};

const ROOT: &str = "/work/app";

pub(crate) struct TestFolder {
    pub(crate) files: Vec<FileRow>,
    pub(crate) panels: RefCell<Vec<PanelEntry>>,
    pub(crate) is_locked: bool,
    closed: RefCell<BTreeSet<String>>,
    stamp: Cell<u64>,
    chat: RefCell<String>,
}

impl TestFolder {
    pub(crate) fn new(
        files: Vec<FileRow>,
        panels: Vec<PanelEntry>,
    ) -> Self {
        Self {
            files,
            panels: RefCell::new(panels),
            is_locked: false,
            closed: RefCell::default(),
            stamp: Cell::default(),
            chat: RefCell::new("t1".to_owned()),
        }
    }

    pub(crate) fn shows(
        &self,
        chat: &str,
    ) {
        chat.clone_into(&mut self.chat.borrow_mut());
    }

    pub(crate) fn toggle(
        &self,
        path: String,
    ) {
        let mut closed = self.closed.borrow_mut();
        if !closed.remove(&path) {
            closed.insert(path);
        }
        self.stamp.set(self.stamp.get() + 1);
    }
}

impl FilesSource for TestFolder {
    fn files(&self) -> Vec<FileRow> {
        let closed = self.closed.borrow();
        let is_hidden = |row: &&FileRow| closed.iter().any(|folder| is_within(row, folder));
        let seen = self.files.iter().filter(|row| !is_hidden(row));
        seen.map(|row| folded(row, &closed)).collect()
    }

    fn files_stamp(&self) -> Option<u64> {
        Some(self.stamp.get())
    }
}

impl FileTreeViewSource for TestFolder {
    fn file_tree_view(&self) -> FileTreeView {
        FileTreeView::default()
    }
}

impl FolderSource for TestFolder {
    fn folder_phase(&self) -> FolderPhase {
        FolderPhase::Listed
    }

    fn files_chat(&self) -> Option<String> {
        Some(self.chat.borrow().clone())
    }

    fn workspace_root(&self) -> Option<String> {
        Some(ROOT.to_owned())
    }
}

impl ExtensionPanels for TestFolder {
    fn extension_panels(&self) -> Vec<PanelEntry> {
        self.panels.borrow().clone()
    }

    fn panel_context(&self) -> PanelContext {
        PanelContext {
            thread_id: Some("t1".to_owned()),
            ..PanelContext::default()
        }
    }
}

impl FileAccess for TestFolder {
    fn files_locked(&self) -> bool {
        self.is_locked
    }
}

impl RowActions for TestFolder {
    fn move_targets(
        &self,
        _: &RowId,
    ) -> Vec<MoveTarget> {
        Vec::new()
    }
}

fn is_within(
    row: &FileRow,
    folder: &str,
) -> bool {
    let rest = row.path.strip_prefix(folder);
    rest.is_some_and(|rest| rest.starts_with('/'))
}

fn folded(
    row: &FileRow,
    closed: &BTreeSet<String>,
) -> FileRow {
    if !closed.contains(&row.path) {
        return row.clone();
    }
    FileRow {
        kind: FileKind::Directory(Expansion::Collapsed),
        ..row.clone()
    }
}

pub(crate) fn file(
    path: &str,
    kind: FileKind,
) -> FileRow {
    let depth = path.matches('/').count();
    FileRow {
        path: path.to_owned(),
        name: path.rsplit('/').next().unwrap_or(path).to_owned(),
        depth: u8::try_from(depth).unwrap(),
        kind,
        badges: Vec::new(),
    }
}

pub(crate) fn folder(path: &str) -> FileRow {
    file(path, FileKind::Directory(Expansion::Expanded))
}

pub(crate) fn some_files() -> Vec<FileRow> {
    let changed = Badge {
        icon: None,
        text: Some("M".to_owned()),
        tone: Tone::Warning,
        tooltip: None,
        lead: false,
        compact: false,
    };
    vec![
        folder("src"),
        FileRow {
            badges: vec![changed],
            ..file("src/lib.rs", FileKind::File)
        },
        file("README.md", FileKind::File),
    ]
}

pub(crate) fn env_file() -> FileRow {
    file(".env", FileKind::File)
}

pub(crate) fn many_files(count: usize) -> Vec<FileRow> {
    let named = |nth| file(&format!("file-{nth:05}.rs"), FileKind::File);
    (0..count).map(named).collect()
}
