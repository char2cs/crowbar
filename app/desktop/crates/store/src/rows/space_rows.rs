use std::collections::HashMap;

use sidebar::{Row, Worktree};

use crate::live::ChatRecord;
use crate::live::Entities;
use crate::live::FolderRecord;
use crate::live::PendingRow;
use crate::live::ThreadRecord;
use crate::rows::decor::Decor;
use crate::rows::emitter::Emitter;
use crate::rows::forest::{self, Item, ItemKind};

pub(crate) fn drawn_from_legacy(
    store: &Entities,
    space: &str,
) -> bool {
    store.repos.values().any(|repo| repo.project_id == space)
        || store.workspaces.values().any(|ws| ws.project_id == space)
}

pub(crate) fn of(
    store: &Entities,
    space: &str,
    pending: &[PendingRow],
    decor: &Decor<'_>,
) -> Vec<Row> {
    let owners = owners_of(store, space);
    let items = items_of(store, space, pending);
    let trees = forest::fold_owners(forest::build(&items), &owners);
    let emitter = Emitter {
        store,
        pending,
        owners: &owners,
        folders: Worktree::Shared,
        threads: Worktree::Shared,
        repos: &HashMap::new(),
        decor: Some(decor),
    };
    emitter.rows(&trees, 0)
}

fn drawn_folders<'a>(
    store: &'a Entities,
    space: &'a str,
) -> impl Iterator<Item = &'a FolderRecord> {
    store
        .folders
        .values()
        .filter(move |folder| folder.space_id == space || folder.project_id == space)
        .filter(|folder| !folder.detached)
}

fn owners_of(
    store: &Entities,
    space: &str,
) -> HashMap<String, String> {
    drawn_folders(store, space)
        .filter(|folder| !folder.for_thread.is_empty())
        .map(|folder| (folder.id.clone(), folder.for_thread.clone()))
        .collect()
}

fn items_of(
    store: &Entities,
    space: &str,
    pending: &[PendingRow],
) -> Vec<Item> {
    let folders = drawn_folders(store, space).map(folder_item);
    let chats = store
        .chats
        .values()
        .filter(|chat| chat.project_id == space)
        .map(|chat| chat_item(chat, store.threads.get(&chat.id)));
    let waiting = pending
        .iter()
        .filter(|row| row.project == space && store.chats.get(&row.id).is_none())
        .map(pending_item);
    folders.chain(chats).chain(waiting).collect()
}

fn folder_item(folder: &FolderRecord) -> Item {
    Item {
        id: folder.id.clone(),
        kind: kind_of(folder),
        order: folder.order,
        created: folder.created_at.clone(),
        filed: folder.parent_id.clone(),
        ground: String::new(),
    }
}

fn kind_of(folder: &FolderRecord) -> ItemKind {
    if folder.for_thread.is_empty() {
        return ItemKind::Folder;
    }
    ItemKind::Workspace
}

fn chat_item(
    chat: &ChatRecord,
    placed: Option<&ThreadRecord>,
) -> Item {
    let (filed, ground, order) = match placed {
        Some(thread) if !thread.parent_thread_id.is_empty() => (
            thread.parent_thread_id.clone(),
            thread.folder_id.clone(),
            thread.order,
        ),
        Some(thread) => (thread.folder_id.clone(), String::new(), thread.order),
        None => (chat.parent_id.clone(), String::new(), chat.order),
    };
    Item {
        id: chat.id.clone(),
        kind: ItemKind::Chat,
        order,
        created: chat.created_at.clone(),
        filed,
        ground,
    }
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
    use sidebar::{Activity, Nesting, OperationPhase, RowKind, Titling};

    use super::*;
    use crate::live::IconCache;
    use crate::rows::look::UNTITLED_CHAT;
    use crate::slots::SlotStore;

    fn drawn(
        store: &Entities,
        space: &str,
        pending: &[PendingRow],
    ) -> Vec<Row> {
        let slots = SlotStore::default();
        let icons = IconCache::default();
        let decor = Decor::new((space, &slots, &icons), BTreeSet::new());
        of(store, space, pending, &decor)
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

    fn chat_row(
        id: &str,
        data: Value,
    ) -> Frame {
        Frame::Entity {
            scope: "spaces".into(),
            kind: "chat".into(),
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

    fn threads() -> Vec<Frame> {
        vec![
            tree_row(
                "thread",
                "main",
                json!({"thread": "main", "folderId": "repo"}),
            ),
            tree_row(
                "thread",
                "owner",
                json!({"thread": "owner", "folderId": "wt"}),
            ),
            tree_row(
                "thread",
                "talk",
                json!({"thread": "talk", "folderId": "wt", "parentThreadId": "owner"}),
            ),
            tree_row("thread", "loose", json!({"thread": "loose", "order": 9})),
            chat_row("main", json!({"id": "main", "projectId": "p"})),
            chat_row(
                "owner",
                json!({"id": "owner", "projectId": "p", "title": "Fix it", "working": true}),
            ),
            chat_row(
                "talk",
                json!({"id": "talk", "projectId": "p", "title": "Idea"}),
            ),
            chat_row("loose", json!({"id": "loose", "projectId": "p"})),
        ]
    }

    #[test]
    fn owned_folders_and_their_threads_draw_as_one_row() {
        let rows = drawn(&held(worktree_and_threads()), "p", &[]);
        assert_eq!(rows[0].nesting, Nesting::Parent);
        assert_eq!(rows[1].nesting, Nesting::Parent);
        assert_eq!(rows[1].activity, Activity::Working);
        assert_eq!(rows[1].worktree, Worktree::Owned);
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
            scope: String::new(),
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

    #[test]
    fn a_legacy_space_is_left_to_the_old_path() {
        let mut frames = worktree_and_threads();
        frames.push(Frame::Entity {
            scope: "spaces".into(),
            kind: "repo".into(),
            id: "r".into(),
            v: 1,
            data: Some(json!({"id": "r", "projectId": "legacy"})),
            gone: false,
        });
        let store = held(frames);
        assert!(drawn_from_legacy(&store, "legacy"));
        assert!(!drawn_from_legacy(&store, "p"));
    }

    fn another_space_frames() -> Vec<Frame> {
        plus([chat_row("far", json!({"id": "far", "projectId": "q"}))])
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
    const FOLDER_ALONE: [Line<'static>; 6] = [
        ("main", RowKind::Folder, 0, "crowbar"),
        ("wt", RowKind::Folder, 1, "feat"),
        ("owner", RowKind::Chat, 0, "Fix it"),
        ("talk", RowKind::Chat, 1, "Idea"),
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

    const CASES: [Scenario; 6] = [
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
    ];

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

    fn assert_inside_off_view(row: &Row) {
        assert!(row.greyed, "what is inside an off enterable folder");
        assert_eq!(row.view, None, "only its owner's folders open a view");
        assert_eq!(row.owner_off.as_deref(), Some("git"));
    }

    #[test]
    fn an_owned_row_wears_its_style_its_owner_and_the_decorations_pushed_to_it() {
        let mut frames = worktree_and_threads();
        frames.push(git_repo_frame());
        let slots = lock_badge_slots();
        let icons = IconCache::default();
        let off = BTreeSet::from(["git".to_owned()]);
        let decor = Decor::new(("p", &slots, &icons), off);
        let rows = of(&held(frames), "p", &[], &decor);
        let repo = &rows[0];
        assert_eq!(repo.owner.as_deref(), Some("git"));
        assert_eq!(repo.mark, Some(sidebar::Mark::Emoji("🦀".into())));
        assert_eq!(repo.font, sidebar::Font::Mono);
        let off = (repo.greyed, repo.owner_off.is_some());
        assert_eq!(off, (true, true), "an off owner greys its enterable folder");
        assert_eq!(repo.view.as_deref(), Some("tree"), "the folder's view");
        assert!(rows[1].badges.iter().any(|badge| badge.lead));
        assert_inside_off_view(&rows[1]);
        assert_eq!(rows[1].subtitle.len(), 1, "the style label is the subtitle");
        assert_eq!(rows[1].font, sidebar::Font::Text);
        assert_eq!(rows[3].owner, None);
    }
}
