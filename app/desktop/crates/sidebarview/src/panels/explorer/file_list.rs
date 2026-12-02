use std::rc::Rc;

use sidebar::{Editing, FileRow, FileTreeView};

use crate::panels::explorer::search::matching;
use crate::sidebar::Sidebar;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct ListKey {
    pub(crate) stamp: Option<u64>,
    pub(crate) view: FileTreeView,
    pub(crate) query: String,
    pub(crate) draft: Option<String>,
}

#[derive(Debug, Clone, Copy)]
struct Draft {
    at: usize,
    depth: u8,
}

pub(crate) enum Slot<'a> {
    File(&'a FileRow),
    Draft { dir: &'a str, depth: u8 },
}

#[derive(Debug)]
pub(crate) struct FileList {
    pub(crate) rows: Rc<[FileRow]>,
    pub(crate) depths: Rc<[u8]>,
    pub(crate) listed: usize,
    draft: Option<Draft>,
    key: ListKey,
}

fn draft_slot(
    rows: &[FileRow],
    dir: &str,
) -> Option<Draft> {
    if dir.is_empty() {
        return Some(Draft { at: 0, depth: 0 });
    }
    let owner = rows.iter().position(|row| row.path == dir)?;
    let depth = rows.get(owner)?.depth.saturating_add(1);
    Some(Draft {
        at: owner + 1,
        depth,
    })
}

impl FileList {
    pub(crate) fn of(
        files: Vec<FileRow>,
        key: ListKey,
    ) -> Self {
        let listed = files.len();
        let shown = matching(key.view.visible(files), &key.query);
        let rows = if key.view.compact_folders {
            FileRow::compacted(&shown)
        } else {
            shown
        };
        let draft = key.draft.as_deref().and_then(|dir| draft_slot(&rows, dir));
        let mut depths: Vec<u8> = rows.iter().map(|row| row.depth).collect();
        if let Some(draft) = draft {
            depths.insert(draft.at, draft.depth);
        }
        Self {
            rows: rows.into(),
            depths: depths.into(),
            listed,
            draft,
            key,
        }
    }

    pub(crate) fn view(&self) -> &FileTreeView {
        &self.key.view
    }

    pub(crate) fn len(&self) -> usize {
        self.depths.len()
    }

    pub(crate) fn slot(
        &self,
        at: usize,
    ) -> Option<Slot<'_>> {
        let Some(draft) = self.draft else {
            return self.rows.get(at).map(Slot::File);
        };
        if at == draft.at {
            let dir = self.key.draft.as_deref()?;
            return Some(Slot::Draft {
                dir,
                depth: draft.depth,
            });
        }
        let nth = if at > draft.at { at - 1 } else { at };
        self.rows.get(nth).map(Slot::File)
    }
}

impl Sidebar {
    fn list_key(&self) -> ListKey {
        let draft = match self.tree.editing() {
            Editing::Creating { dir, .. } => Some(dir.clone()),
            _ => None,
        };
        let query = self.search.as_ref().map(|search| search.query.trim());
        ListKey {
            stamp: self.data.files_stamp(),
            view: self.data.file_tree_view(),
            query: query.unwrap_or_default().to_owned(),
            draft,
        }
    }

    pub(crate) fn file_list(&mut self) -> Rc<FileList> {
        let key = self.list_key();
        let held = self.lists.files.as_ref();
        if let Some(list) = held.filter(|list| key.stamp.is_some() && list.key == key) {
            return Rc::clone(list);
        }
        let list = Rc::new(FileList::of(self.data.files(), key));
        self.lists.files = Some(Rc::clone(&list));
        list
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Expansion, FileKind, GitStatus};

    use super::*;

    fn file(
        path: &str,
        depth: u8,
        kind: FileKind,
    ) -> FileRow {
        FileRow {
            path: path.into(),
            name: path.rsplit('/').next().unwrap_or(path).into(),
            depth,
            kind,
            status: GitStatus::Clean,
        }
    }

    fn files() -> Vec<FileRow> {
        let open = FileKind::Directory(Expansion::Expanded);
        vec![
            file("docs", 0, open),
            file("docs/guide.md", 1, FileKind::File),
            file("src", 0, open),
            file("src/lib.rs", 1, FileKind::File),
            file("src/main.rs", 1, FileKind::File),
        ]
    }

    fn key(change: impl FnOnce(&mut ListKey)) -> ListKey {
        let mut key = ListKey {
            stamp: Some(1),
            view: FileTreeView::default(),
            query: String::new(),
            draft: None,
        };
        change(&mut key);
        key
    }

    fn paths(list: &FileList) -> Vec<&str> {
        let rows = list.rows.iter();
        rows.map(|row| row.path.as_str()).collect()
    }

    #[test]
    fn the_list_keeps_what_the_query_and_the_view_show_with_one_depth_per_row() {
        let list = FileList::of(files(), key(|key| key.query = "lib".into()));
        assert_eq!(paths(&list), ["src", "src/lib.rs"]);
        assert_eq!(&*list.depths, [0, 1]);
        assert_eq!((list.listed, list.len()), (5, 2));
    }

    #[test]
    fn a_chain_of_single_folders_shares_a_row_when_the_view_compacts() {
        let open = FileKind::Directory(Expansion::Expanded);
        let chain = vec![
            file("a", 0, open),
            file("a/b", 1, open),
            file("a/b/c.rs", 2, FileKind::File),
        ];
        let list = FileList::of(chain, key(|key| key.view.compact_folders = true));
        assert_eq!(paths(&list), ["a/b", "a/b/c.rs"]);
        assert_eq!(&*list.depths, [0, 1]);
    }

    #[test]
    fn a_new_entry_slot_sits_below_its_directory_one_level_down() {
        let list = FileList::of(files(), key(|key| key.draft = Some("src".into())));
        assert_eq!(&*list.depths, [0, 1, 0, 1, 1, 1]);
        let slots: Vec<String> = (0..list.len())
            .filter_map(|at| list.slot(at))
            .map(|slot| match slot {
                Slot::File(row) => row.path.clone(),
                Slot::Draft { dir, depth } => format!("draft:{dir}@{depth}"),
            })
            .collect();
        assert_eq!(
            slots,
            [
                "docs",
                "docs/guide.md",
                "src",
                "draft:src@1",
                "src/lib.rs",
                "src/main.rs"
            ]
        );
        assert!(list.slot(list.len()).is_none());
    }

    #[test]
    fn a_new_entry_at_the_root_comes_first_and_one_for_a_missing_directory_is_dropped() {
        let root = FileList::of(files(), key(|key| key.draft = Some(String::new())));
        assert_eq!(&*root.depths, [0, 0, 1, 0, 1, 1]);
        assert!(matches!(root.slot(0), Some(Slot::Draft { depth: 0, .. })));
        let missing = FileList::of(files(), key(|key| key.draft = Some("gone".into())));
        assert_eq!(missing.len(), 5);
    }
}
