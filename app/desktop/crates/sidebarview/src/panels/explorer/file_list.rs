use std::rc::Rc;

use sidebar::{Editing, FileRow, FileTreeView};

mod draft;
mod list_key;
mod slot;

pub(crate) use list_key::ListKey;
pub(crate) use slot::Slot;

use draft::Draft;

use crate::panels::explorer::search::matching;
use crate::sidebar::Sidebar;

#[derive(Debug)]
pub(crate) struct FileList {
    pub(crate) rows: Rc<[FileRow]>,
    pub(crate) depths: Rc<[u8]>,
    pub(crate) listed: usize,
    draft: Option<Draft>,
    key: ListKey,
}

fn collapsed(
    view: &FileTreeView,
    shown: Vec<FileRow>,
) -> Vec<FileRow> {
    if view.compact_folders {
        return FileRow::compacted(&shown);
    }
    shown
}

impl FileList {
    pub(crate) fn of(
        files: Vec<FileRow>,
        key: ListKey,
    ) -> Self {
        let listed = files.len();
        let shown = matching(key.view.visible(files), &key.query);
        let rows = collapsed(&key.view, shown);
        let draft = key
            .draft
            .as_deref()
            .and_then(|dir| Draft::beneath(&rows, dir));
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

    fn draft_slot(
        &self,
        draft: Draft,
    ) -> Option<Slot<'_>> {
        let dir = self.key.draft.as_deref()?;
        Some(Slot::Draft {
            dir,
            depth: draft.depth,
        })
    }

    pub(crate) fn slot(
        &self,
        at: usize,
    ) -> Option<Slot<'_>> {
        let Some(draft) = self.draft else {
            return self.rows.get(at).map(Slot::File);
        };
        if at == draft.at {
            return self.draft_slot(draft);
        }
        self.rows
            .get(at - usize::from(at > draft.at))
            .map(Slot::File)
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

    fn searched(
        query: &str,
        draft: Option<&str>,
    ) -> FileList {
        let key = key(|key| {
            key.query = query.into();
            key.draft = draft.map(Into::into);
        });
        FileList::of(files(), key)
    }

    type Case = (&'static str, Option<&'static str>, &'static [u8]);

    #[test]
    fn the_list_keeps_what_the_query_and_the_draft_show_with_one_depth_per_slot() {
        let cases: [Case; 4] = [
            ("lib", None, &[0, 1]),
            ("", Some("src"), &[0, 1, 0, 1, 1, 1]),
            ("", Some(""), &[0, 0, 1, 0, 1, 1]),
            ("", Some("gone"), &[0, 1, 0, 1, 1]),
        ];
        for (query, draft, depths) in cases {
            let list = searched(query, draft);
            assert_eq!(&*list.depths, depths, "{query:?} {draft:?}");
            assert_eq!((list.listed, list.len()), (5, depths.len()));
        }
        let found = searched("lib", None);
        assert_eq!(paths(&found), ["src", "src/lib.rs"]);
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
    fn a_new_entry_slot_sits_below_its_directory_and_the_root_one_comes_first() {
        let list = FileList::of(files(), key(|key| key.draft = Some("src".into())));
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
        let root = FileList::of(files(), key(|key| key.draft = Some(String::new())));
        assert!(matches!(root.slot(0), Some(Slot::Draft { depth: 0, .. })));
    }
}
