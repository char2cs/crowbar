use std::collections::{HashMap, HashSet};

use sidebar::Row;

use crate::model::live::Entities;
use crate::model::live::FolderRecord;
use crate::model::live::PendingRow;
use crate::model::live::Placing;
use crate::model::live::ThreadRecord;
use crate::model::sidebar::rows::appearance::decor::Decor;
use crate::model::sidebar::rows::emission::emitter::Emitter;
use crate::model::sidebar::rows::forest::{self, Item, ItemKind};

pub(crate) fn of(
    store: &Entities,
    (pending, placings): (&[PendingRow], &[&Placing]),
    decor: &Decor<'_>,
) -> Vec<Row> {
    let space = decor.space();
    let owners = owners_of(store, space);
    let items = items_of(store, (space, &owners), pending);
    let folded = forest::fold_owners(forest::build(&items), &owners);
    let gone = gone_folders(store, space);
    let moved = placings.iter().fold(folded, |trees, placing| {
        forest::placed(trees, (&owners, &gone), placing)
    });
    let trees = forest::spliced(moved, &gone);
    let emitter = Emitter {
        store,
        pending,
        owners: &owners,
        decor,
    };
    emitter.rows(&trees, 0)
}

fn space_folders<'a>(
    store: &'a Entities,
    space: &'a str,
) -> impl Iterator<Item = &'a FolderRecord> {
    store
        .folders
        .values()
        .filter(move |folder| folder.space_id == space)
}

fn gone_folders(
    store: &Entities,
    space: &str,
) -> HashSet<String> {
    space_folders(store, space)
        .filter(|folder| folder.detached)
        .map(|folder| folder.id.clone())
        .collect()
}

fn owners_of(
    store: &Entities,
    space: &str,
) -> HashMap<String, String> {
    space_folders(store, space)
        .filter_map(|folder| Some((folder.id.clone(), folder.own_thread()?.to_owned())))
        .collect()
}

fn items_of(
    store: &Entities,
    (space, owners): (&str, &HashMap<String, String>),
    pending: &[PendingRow],
) -> Vec<Item> {
    let homes: HashMap<&str, &str> = owners
        .iter()
        .map(|(folder, thread)| (thread.as_str(), folder.as_str()))
        .collect();
    let folders = space_folders(store, space).map(folder_item);
    let chats = store
        .threads
        .values()
        .filter(|thread| thread.space_id == space)
        .map(|thread| thread_item(thread, &homes));
    let waiting = pending
        .iter()
        .filter(|row| row.project == space && store.threads.get(&row.id).is_none())
        .map(pending_item);
    folders.chain(chats).chain(waiting).collect()
}

fn folder_item(folder: &FolderRecord) -> Item {
    let (filed, ground) = filed_under(&folder.parent_thread_id, &folder.parent_id);
    Item {
        id: folder.id.clone(),
        kind: kind_of(folder),
        order: folder.order,
        created: String::new(),
        filed,
        ground,
    }
}

fn kind_of(folder: &FolderRecord) -> ItemKind {
    if folder.for_thread.is_empty() {
        return ItemKind::Folder;
    }
    ItemKind::Owned
}

fn thread_item(
    thread: &ThreadRecord,
    homes: &HashMap<&str, &str>,
) -> Item {
    let (filed, ground) = homes.get(thread.thread.as_str()).map_or_else(
        || filed_under(&thread.parent_thread_id, &thread.folder_id),
        |home| filed_under("", home),
    );
    Item {
        id: thread.thread.clone(),
        kind: ItemKind::Chat,
        order: thread.order,
        created: thread.created_at.clone(),
        filed,
        ground,
    }
}

fn filed_under(
    parent_thread: &str,
    folder: &str,
) -> (String, String) {
    if parent_thread.is_empty() {
        return (folder.to_owned(), String::new());
    }
    (parent_thread.to_owned(), folder.to_owned())
}

fn pending_item(row: &PendingRow) -> Item {
    Item {
        id: row.id.clone(),
        kind: ItemKind::Chat,
        order: i64::MAX,
        created: String::new(),
        filed: row.parent.clone(),
        ground: String::new(),
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use daemonapi::Frame;
    use serde_json::{Value, json};
    use sidebar::{Activity, Nesting, OperationPhase, RowId, RowKind, Titling};

    use super::*;
    use crate::model::live::IconCache;
    use crate::model::sidebar::rows::appearance::look::UNTITLED_CHAT;
    use crate::slots::SlotStore;

    fn drawn(
        store: &Entities,
        space: &str,
        pending: &[PendingRow],
    ) -> Vec<Row> {
        let slots = SlotStore::default();
        let icons = IconCache::default();
        let decor = Decor::new((space, &slots, &icons), BTreeSet::new());
        of(store, (pending, &[]), &decor)
    }

    fn tree_row(
        kind: &str,
        id: &str,
        data: Value,
    ) -> Frame {
        Frame::Entity {
            scope: "space:p".into(),
            kind: kind.into(),
            id: id.into(),
            v: 1,
            data: Some(data),
            gone: false,
        }
    }

    fn held(frames: Vec<Frame>) -> Entities {
        let mut store = Entities::default();
        for frame in frames {
            store.apply(frame);
        }
        store
    }

    type Line<'a> = (&'a str, RowKind, u8, &'a str);

    fn lines(rows: &[Row]) -> Vec<Line<'_>> {
        rows.iter()
            .map(|row| (row.id.as_str(), row.kind, row.depth, row.label.as_str()))
            .collect()
    }

    fn worktree_and_threads() -> Vec<Frame> {
        folders().into_iter().chain(threads()).collect()
    }

    fn plus(extra: impl IntoIterator<Item = Frame>) -> Vec<Frame> {
        worktree_and_threads().into_iter().chain(extra).collect()
    }

    fn folders() -> Vec<Frame> {
        vec![
            tree_row(
                "folder",
                "repo",
                json!({"id": "repo", "spaceId": "p", "forThread": "main",
                    "style": {"titleFrom": "label", "label": "crowbar"}}),
            ),
            tree_row(
                "folder",
                "wt",
                json!({"id": "wt", "spaceId": "p", "parentId": "repo", "forThread": "owner",
                    "style": {"titleFrom": "thread", "label": "feat"}}),
            ),
            tree_row(
                "folder",
                "notes",
                json!({"id": "notes", "spaceId": "p", "order": 5, "style": {"label": "Notes"}}),
            ),
        ]
    }

    fn thread_row(data: Value) -> Frame {
        let id = data["thread"].as_str().unwrap_or_default().to_owned();
        let mut data = data;
        if data["spaceId"].is_null() {
            data["spaceId"] = json!("p");
        }
        tree_row("thread", &id, data)
    }

    fn threads() -> Vec<Frame> {
        vec![
            thread_row(json!({"thread": "main", "folderId": "repo"})),
            thread_row(
                json!({"thread": "owner", "folderId": "wt", "title": "Fix it", "state": "running"}),
            ),
            thread_row(
                json!({"thread": "talk", "folderId": "wt", "parentThreadId": "owner", "title": "Idea"}),
            ),
            thread_row(json!({"thread": "loose", "order": 9})),
        ]
    }

    #[test]
    fn owned_folders_and_their_threads_draw_as_one_row() {
        let rows = drawn(&held(worktree_and_threads()), "p", &[]);
        assert_eq!(rows[0].nesting, Nesting::Parent);
        assert_eq!(rows[1].nesting, Nesting::Parent);
        assert_eq!(rows[1].activity, Activity::Working);
        assert_eq!(rows[4].titling, Titling::Provisional);
    }

    fn a_folder_without_its_thread_frames() -> Vec<Frame> {
        let folder = tree_row(
            "folder",
            "wt",
            json!({"id": "wt", "spaceId": "p", "parentId": "repo", "forThread": "gone",
                "style": {"titleFrom": "thread", "label": "feat"},
                "state": {"kind": "failed", "reason": "no disk"}}),
        );
        let thread_gone = Frame::Entity {
            scope: "space:p".into(),
            kind: "thread".into(),
            id: "owner".into(),
            v: 2,
            data: None,
            gone: true,
        };
        plus([folder, thread_gone])
    }

    fn a_busy_folder_frames() -> Vec<Frame> {
        plus([tree_row(
            "folder",
            "wt",
            json!({"id": "wt", "spaceId": "p", "parentId": "repo", "forThread": "owner",
                "style": {"titleFrom": "label", "label": "feat"},
                "state": {"kind": "busy", "operation": "op"}}),
        )])
    }

    fn a_detached_folder_frames() -> Vec<Frame> {
        plus([tree_row(
            "folder",
            "repo",
            json!({"id": "repo", "spaceId": "p", "forThread": "main", "detached": true,
                "style": {"titleFrom": "label", "label": "crowbar"}}),
        )])
    }

    fn a_pending_thread_frames() -> Vec<Frame> {
        vec![tree_row(
            "folder",
            "wt",
            json!({"id": "wt", "spaceId": "p", "forThread": "new",
                "style": {"titleFrom": "thread", "label": "feat"},
                "state": {"kind": "busy"}}),
        )]
    }

    fn the_pending_thread() -> Vec<PendingRow> {
        vec![PendingRow {
            id: "new".into(),
            label: "New thread".into(),
            project: "p".into(),
            parent: "wt".into(),
            failure: None,
            operation: Some("op".into()),
        }]
    }

    #[test]
    fn a_folder_shows_its_state_and_a_pending_thread_its_provisional_title() {
        let failed = OperationPhase::Failed {
            reason: "no disk".into(),
        };
        let states = [
            (a_folder_without_its_thread_frames(), failed),
            (a_busy_folder_frames(), OperationPhase::Running),
        ];
        for (frames, phase) in states {
            let rows = drawn(&held(frames), "p", &[]);
            let shown = rows[1].operation.as_ref().map(|op| op.phase.clone());
            assert_eq!(shown, Some(phase));
        }
        let rows = drawn(&held(a_pending_thread_frames()), "p", &the_pending_thread());
        assert_eq!(rows[0].titling, Titling::Provisional);
    }

    fn branch(
        (id, thread): (&str, &str),
        (folder, above): (&str, &str),
    ) -> Frame {
        let data = json!({"id": id, "spaceId": "p", "parentId": folder, "owner": "git",
            "parentThreadId": above, "forThread": thread});
        tree_row("folder", id, data)
    }

    #[test]
    fn a_git_thread_names_its_branch_only_when_the_thread_above_it_is_in_another_one() {
        let cases = [("repo", None), ("wt", Some("main"))];
        for (talks_in, filed_in) in cases {
            let frames = [
                branch(("repo", "main"), ("", "")),
                branch(("wt", "owner"), ("repo", "")),
                branch(("sub", "kid"), ("repo", "plain")),
                thread_row(json!({"thread": "plain", "folderId": talks_in})),
                thread_row(json!({"thread": "kid", "folderId": "sub", "parentThreadId": "plain"})),
            ];
            let rows = drawn(&held(plus(frames)), "p", &[]);
            let kid = rows.iter().find(|row| row.id == RowId::from("kid"));
            let kid = kid.expect("the git thread");
            assert_eq!(kid.filed_in, filed_in.map(RowId::from), "{talks_in}");
        }
    }

    fn another_space_frames() -> Vec<Frame> {
        plus([thread_row(json!({"thread": "far", "spaceId": "q"}))])
    }

    fn git_folder(
        (id, thread): (&str, &str),
        (parent, order): (&str, i64),
    ) -> [Frame; 2] {
        let folder = json!({"id": id, "spaceId": "p", "parentId": "repo", "order": order,
            "parentThreadId": parent, "forThread": thread});
        let held = json!({"thread": thread, "folderId": id, "parentThreadId": parent,
            "title": thread});
        [tree_row("folder", id, folder), thread_row(held)]
    }

    fn a_git_thread_below_a_plain_thread_frames() -> Vec<Frame> {
        let above = thread_row(json!({"thread": "plain", "folderId": "repo", "title": "Plain"}));
        let below = thread_row(
            json!({"thread": "note", "folderId": "sub", "parentThreadId": "kid", "title": "note"}),
        );
        let beside = thread_row(json!({"thread": "later", "folderId": "repo",
            "parentThreadId": "plain", "order": 1, "title": "later"}));
        let git = git_folder(("sub", "kid"), ("plain", 0));
        plus([above, below, beside].into_iter().chain(git))
    }

    fn a_git_thread_below_an_unknown_thread_frames() -> Vec<Frame> {
        plus(git_folder(("sub", "kid"), ("missing", 1)))
    }

    fn git_threads_below_a_worktree_and_a_branch_thread_frames() -> Vec<Frame> {
        let inner = git_folder(("sub", "kid"), ("owner", 0));
        let branch = git_folder(("side", "fork"), ("main", 1));
        plus(inner.into_iter().chain(branch))
    }

    fn a_git_thread_that_holds_its_parent_frames() -> Vec<Frame> {
        let above = thread_row(json!({"thread": "plain", "folderId": "sub", "title": "Plain"}));
        let below = thread_row(json!({"thread": "note", "folderId": "sub",
            "parentThreadId": "plain", "title": "note"}));
        let git = git_folder(("sub", "kid"), ("plain", 1));
        plus([above, below].into_iter().chain(git))
    }

    fn two_git_threads_under_each_other_frames() -> Vec<Frame> {
        let one = git_folder(("one", "first"), ("second", 1));
        let two = git_folder(("two", "second"), ("first", 2));
        plus(one.into_iter().chain(two))
    }

    type Scenario = (
        &'static str,
        fn() -> Vec<Frame>,
        (&'static str, fn() -> Vec<PendingRow>),
        &'static [Line<'static>],
    );

    const OWNED: [Line<'static>; 5] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("owner", RowKind::Chat, 1, "Fix it"),
        ("talk", RowKind::Chat, 2, "Idea"),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];
    const FOLDER_ALONE: [Line<'static>; 5] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("wt", RowKind::Folder, 1, "feat"),
        ("talk", RowKind::Chat, 2, "Idea"),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];
    const LABELLED: [Line<'static>; 5] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("owner", RowKind::Folder, 1, "feat"),
        ("talk", RowKind::Chat, 2, "Idea"),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];
    const DETACHED: [Line<'static>; 5] = [
        ("owner", RowKind::Chat, 0, "Fix it"),
        ("talk", RowKind::Chat, 1, "Idea"),
        ("main", RowKind::Chat, 0, UNTITLED_CHAT),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];
    const PENDING: [Line<'static>; 1] = [("new", RowKind::Chat, 0, "New thread")];
    const FAR: [Line<'static>; 1] = [("far", RowKind::Chat, 0, UNTITLED_CHAT)];
    const BELOW_A_THREAD: [Line<'static>; 9] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("owner", RowKind::Chat, 1, "Fix it"),
        ("talk", RowKind::Chat, 2, "Idea"),
        ("plain", RowKind::Chat, 1, "Plain"),
        ("kid", RowKind::Chat, 2, "kid"),
        ("note", RowKind::Chat, 3, "note"),
        ("later", RowKind::Chat, 2, "later"),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];
    const BELOW_UNKNOWN: [Line<'static>; 6] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("owner", RowKind::Chat, 1, "Fix it"),
        ("talk", RowKind::Chat, 2, "Idea"),
        ("kid", RowKind::Chat, 1, "kid"),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];
    const BELOW_OWN_THREADS: [Line<'static>; 7] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("owner", RowKind::Chat, 1, "Fix it"),
        ("kid", RowKind::Chat, 2, "kid"),
        ("talk", RowKind::Chat, 2, "Idea"),
        ("fork", RowKind::Chat, 1, "fork"),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];

    const A_LOOP: [Line<'static>; 8] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("owner", RowKind::Chat, 1, "Fix it"),
        ("talk", RowKind::Chat, 2, "Idea"),
        ("kid", RowKind::Chat, 1, "kid"),
        ("plain", RowKind::Chat, 2, "Plain"),
        ("note", RowKind::Chat, 3, "note"),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];
    const TWO_LOOPED: [Line<'static>; 7] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("owner", RowKind::Chat, 1, "Fix it"),
        ("talk", RowKind::Chat, 2, "Idea"),
        ("first", RowKind::Chat, 1, "first"),
        ("second", RowKind::Chat, 1, "second"),
        ("notes", RowKind::Folder, 0, "Notes"),
        ("loose", RowKind::Chat, 0, UNTITLED_CHAT),
    ];

    const CASES: [Scenario; 11] = [
        (
            "a git thread that holds its own parent falls back to its folder",
            a_git_thread_that_holds_its_parent_frames,
            ("p", Vec::new),
            &A_LOOP,
        ),
        (
            "two git threads under each other fall back to their folders",
            two_git_threads_under_each_other_frames,
            ("p", Vec::new),
            &TWO_LOOPED,
        ),
        (
            "owned folders and their threads draw as one row",
            worktree_and_threads,
            ("p", Vec::new),
            &OWNED,
        ),
        (
            "a folder without its thread draws from its label",
            a_folder_without_its_thread_frames,
            ("p", Vec::new),
            &FOLDER_ALONE,
        ),
        (
            "a label-titled folder ignores the thread title",
            a_busy_folder_frames,
            ("p", Vec::new),
            &LABELLED,
        ),
        (
            "a detached folder is not drawn and its children show at space level",
            a_detached_folder_frames,
            ("p", Vec::new),
            &DETACHED,
        ),
        (
            "a pending thread keys the folder made for it",
            a_pending_thread_frames,
            ("p", the_pending_thread),
            &PENDING,
        ),
        (
            "another space has its own rows",
            another_space_frames,
            ("q", Vec::new),
            &FAR,
        ),
        (
            "a git thread draws below its parent thread with its own threads below it",
            a_git_thread_below_a_plain_thread_frames,
            ("p", Vec::new),
            &BELOW_A_THREAD,
        ),
        (
            "a git thread with an unknown parent thread draws in its folder",
            a_git_thread_below_an_unknown_thread_frames,
            ("p", Vec::new),
            &BELOW_UNKNOWN,
        ),
        (
            "a git thread draws below a worktree thread and below a branch row's thread",
            git_threads_below_a_worktree_and_a_branch_thread_frames,
            ("p", Vec::new),
            &BELOW_OWN_THREADS,
        ),
    ];

    type Gone<'a> = &'a [(&'a str, i64, &'a str)];
    type Placed<'a> = &'a [(&'a str, i64, &'a str)];

    fn detached_folder((id, order, parent): &(&str, i64, &str)) -> Frame {
        let data = json!({"id": id, "spaceId": "p", "parentId": parent, "order": order,
            "detached": true, "style": {"label": id}});
        tree_row("folder", id, data)
    }

    fn under_repo(
        gone: Gone<'_>,
        placed: Placed<'_>,
    ) -> Vec<String> {
        under_repo_placing(gone, placed, &[])
    }

    fn under_repo_placing(
        gone: Gone<'_>,
        placed: Placed<'_>,
        placings: &[&Placing],
    ) -> Vec<String> {
        let repo = tree_row(
            "folder",
            "repo",
            json!({"id": "repo", "spaceId": "p", "style": {"label": "repo"}}),
        );
        let folders = gone.iter().map(detached_folder);
        let threads = placed.iter().map(|(id, order, folder)| {
            thread_row(json!({"thread": id, "folderId": folder, "order": order}))
        });
        let frames = [repo].into_iter().chain(folders).chain(threads);
        let slots = SlotStore::default();
        let icons = IconCache::default();
        let decor = Decor::new(("p", &slots, &icons), BTreeSet::new());
        of(&held(frames.collect()), (&[], placings), &decor)
            .iter()
            .filter(|row| row.depth == 1)
            .map(|row| row.id.as_str().to_owned())
            .collect()
    }

    #[test]
    fn keeps_the_rows_of_a_gone_folder_together_when_a_row_is_dropped_between_them() {
        let placing = Placing {
            row: "t".into(),
            under: "repo".into(),
            parent: "repo".into(),
            index: 1,
        };

        let rows = under_repo_placing(
            &[("g", 0, "repo")],
            &[("g1", 0, "g"), ("g2", 1, "g"), ("t", 1, "repo")],
            &[&placing],
        );

        assert_eq!(rows, ["g1", "g2", "t"]);
    }

    #[test]
    fn a_gone_folder_that_stood_first() {
        let rows = under_repo(
            &[("g", 0, "repo")],
            &[("g1", 0, "g"), ("g2", 1, "g"), ("a", 1, "repo")],
        );

        assert_eq!(rows, ["g1", "g2", "a"]);
    }

    #[test]
    fn a_gone_folder_that_stood_last() {
        let rows = under_repo(
            &[("g", 1, "repo")],
            &[("a", 0, "repo"), ("g1", 0, "g"), ("g2", 1, "g")],
        );

        assert_eq!(rows, ["a", "g1", "g2"]);
    }

    #[test]
    fn two_gone_folders_side_by_side() {
        let rows = under_repo(
            &[("g", 1, "repo"), ("h", 2, "repo")],
            &[
                ("a", 0, "repo"),
                ("g1", 0, "g"),
                ("g2", 1, "g"),
                ("h1", 0, "h"),
                ("b", 3, "repo"),
            ],
        );

        assert_eq!(rows, ["a", "g1", "g2", "h1", "b"]);
    }

    #[test]
    fn a_gone_folder_inside_a_gone_folder() {
        let rows = under_repo(
            &[("g", 1, "repo"), ("h", 1, "g")],
            &[
                ("a", 0, "repo"),
                ("g1", 0, "g"),
                ("h1", 0, "h"),
                ("g2", 2, "g"),
                ("b", 2, "repo"),
            ],
        );

        assert_eq!(rows, ["a", "g1", "h1", "g2", "b"]);
    }

    #[test]
    fn a_gone_folder_without_threads() {
        let rows = under_repo(&[("g", 1, "repo")], &[("a", 0, "repo"), ("b", 2, "repo")]);

        assert_eq!(rows, ["a", "b"]);
    }

    #[test]
    fn a_reattached_folder() {
        let rows = under_repo(&[], &[("a", 0, "repo"), ("b", 2, "repo")]);
        let back = held(vec![
            tree_row(
                "folder",
                "g",
                json!({"id": "g", "spaceId": "p", "style": {"label": "g"}}),
            ),
            thread_row(json!({"thread": "g2", "folderId": "g", "order": 1})),
            thread_row(json!({"thread": "g1", "folderId": "g", "order": 0})),
        ]);

        assert_eq!(rows, ["a", "b"]);
        let ids: Vec<_> = drawn(&back, "p", &[])
            .iter()
            .map(|row| (row.id.as_str().to_owned(), row.depth))
            .collect();
        assert_eq!(
            ids,
            [
                ("g".to_owned(), 0),
                ("g1".to_owned(), 1),
                ("g2".to_owned(), 1)
            ]
        );
    }

    #[test]
    fn every_space_draws_its_folders_and_threads() {
        for (name, frames, (space, pending), expected) in CASES {
            let rows = drawn(&held(frames()), space, &pending());
            assert_eq!(lines(&rows), expected, "{name}");
        }
    }

    fn git_repo_frame() -> Frame {
        let style = json!({"titleFrom": "label", "label": "crowbar", "font": "mono",
            "icon": "🦀", "view": "tree"});
        let folder = json!({"id": "repo", "spaceId": "p", "forThread": "main",
            "owner": "git", "style": style});
        tree_row("folder", "repo", folder)
    }

    fn lock_badge_slots() -> SlotStore {
        let badge = json!({"icon": "lock", "tone": "warning", "lead": true, "compact": false});
        let entry = json!({"owner": "git", "targetKind": "folder", "targetId": "wt",
            "surface": "row.badges", "items": [{"kind": "badge", "data": badge}]});
        let snapshot = json!({"revision": 1, "entries": [entry]});
        let slots = SlotStore::default();
        slots.open_space("p");
        slots.load("p", serde_json::from_value(snapshot).unwrap());
        slots
    }

    #[test]
    fn an_owned_row_wears_its_style_its_owner_and_the_decorations_pushed_to_it() {
        let mut frames = worktree_and_threads();
        frames.push(git_repo_frame());
        let slots = lock_badge_slots();
        let icons = IconCache::default();
        let off = BTreeSet::from(["git".to_owned()]);
        let decor = Decor::new(("p", &slots, &icons), off);
        let rows = of(&held(frames), (&[], &[]), &decor);
        let repo = &rows[0];
        assert_eq!(repo.owner.as_deref(), Some("git"));
        assert_eq!(repo.mark, Some(sidebar::Mark::Emoji("🦀".into())));
        assert_eq!(repo.font, sidebar::Font::Mono);
        let off = (repo.greyed, repo.owner_off.is_some(), repo.view.as_deref());
        assert_eq!(off, (true, true, Some("tree")), "an off owner greys it");
        assert!(rows[1].badges.iter().any(|badge| badge.lead));
        assert!(rows[1].greyed, "what is inside an off enterable folder");
        assert_eq!(rows[1].subtitle.len(), 1, "the style label is the subtitle");
        assert_eq!(rows[1].font, sidebar::Font::Text);
        assert_eq!(rows[3].owner, None);
    }
}
