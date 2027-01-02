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
use crate::model::sidebar::rows::spaces::waiting_moves;

pub(crate) type Held<'a> = (&'a [PendingRow], &'a [&'a Placing]);

pub(crate) fn of(
    store: &Entities,
    (pending, placings): (&[PendingRow], &[&Placing]),
    decor: &Decor<'_>,
) -> Vec<Row> {
    let owners = owners_of(store, decor.space());
    let waiting = waiting_moves::of(store, decor.space(), &owners);
    let free = |waits: &Placing| !placings.iter().any(|held| held.row == waits.row);
    let waiting: Vec<Placing> = waiting.into_iter().filter(free).collect();
    with(store, (pending, placings), decor, &waiting)
}

pub(crate) fn recorded(
    store: &Entities,
    held: Held<'_>,
    decor: &Decor<'_>,
) -> Vec<Row> {
    with(store, held, decor, &[])
}

fn with(
    store: &Entities,
    held: Held<'_>,
    decor: &Decor<'_>,
    waiting: &[Placing],
) -> Vec<Row> {
    let (pending, placings) = held;
    let space = decor.space();
    let owners = owners_of(store, space);
    let items = items_of(store, space, pending);
    let folded = forest::fold_owners(forest::build(&items), &owners);
    let gone = gone_folders(store, space);
    let moved = placings.iter().fold(folded, |trees, placing| {
        forest::placed(trees, (&owners, &gone), placing)
    });
    let stands = forest::standing(moved, (&owners, &gone), waiting);
    let trees = forest::spliced(stands, &gone);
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
        .filter(|folder| !folder.detached && !folder.for_thread.is_empty())
        .map(|folder| (folder.id.clone(), folder.for_thread.clone()))
        .collect()
}

fn items_of(
    store: &Entities,
    space: &str,
    pending: &[PendingRow],
) -> Vec<Item> {
    let folders = space_folders(store, space).map(folder_item);
    let chats = store
        .threads
        .values()
        .filter(|thread| thread.space_id == space)
        .map(thread_item);
    let waiting = pending
        .iter()
        .filter(|row| row.project == space && store.threads.get(&row.id).is_none())
        .map(pending_item);
    folders.chain(chats).chain(waiting).collect()
}

fn folder_item(folder: &FolderRecord) -> Item {
    Item {
        id: folder.id.clone(),
        kind: kind_of(folder),
        order: folder.order,
        created: String::new(),
        filed: folder.parent_id.clone(),
        ground: String::new(),
    }
}

fn kind_of(folder: &FolderRecord) -> ItemKind {
    if folder.for_thread.is_empty() {
        return ItemKind::Folder;
    }
    ItemKind::Owned
}

fn thread_item(thread: &ThreadRecord) -> Item {
    let (filed, ground) = filed_under(thread);
    Item {
        id: thread.thread.clone(),
        kind: ItemKind::Chat,
        order: thread.order,
        created: thread.created_at.clone(),
        filed,
        ground,
    }
}

fn filed_under(thread: &ThreadRecord) -> (String, String) {
    if thread.parent_thread_id.is_empty() {
        return (thread.folder_id.clone(), String::new());
    }
    (thread.parent_thread_id.clone(), thread.folder_id.clone())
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

    fn waiting(
        thread: &str,
        to: &Value,
    ) -> Frame {
        thread_row(json!({"thread": thread, "order": 9, "movingTo": to}))
    }

    #[test]
    fn a_thread_that_waits_stands_where_it_goes_unless_that_is_not_drawn() {
        const ORDER: [&str; 6] = ["main", "owner", "talk", "notes", "a", "b"];
        let into = |folder: &str, order: usize| json!({"folderId": folder, "order": order});
        let cases = [
            ([into("notes", 0), into("notes", 1)], ORDER),
            ([into("notes", 0), into("gone", 0)], ORDER),
            (
                [into("wt", 0), into("repo", 1)],
                ["main", "owner", "a", "talk", "b", "notes"],
            ),
        ];
        for (to, order) in cases {
            let waits = [waiting("a", &to[0]), waiting("b", &to[1])];
            let rows = drawn(&held(plus(waits)), "p", &[]);
            let ids: Vec<&str> = rows.iter().map(|row| row.id.as_str()).collect();
            let shown: Vec<&str> = ids.into_iter().filter(|id| *id != "loose").collect();
            assert_eq!(shown, order, "{to:?}");
        }
    }

    fn to_the_branch(following: &[&str]) -> Value {
        let mut to = json!({"folderId": "wt", "parentThreadId": "owner", "order": 2_147_483_647});
        if !following.is_empty() {
            to["following"] = json!(following);
        }
        to
    }

    fn told_as_dropped([first, second, third]: [&str; 3]) -> Vec<Frame> {
        let told = |thread: &str, following: &[&str]| waiting(thread, &to_the_branch(following));
        vec![
            told(first, &[]),
            told(first, &[second]),
            told(second, &[]),
            told(first, &[second, third]),
            told(third, &[]),
            told(second, &[third]),
        ]
    }

    #[test]
    fn threads_that_wait_for_a_branch_stand_in_the_order_they_were_dropped() {
        let drops = [
            ["ant", "cat", "bee"],
            ["fox", "dog", "eel"],
            ["gnu", "hen", "ibis"],
            ["c", "b", "a"],
        ];
        for dropped in drops {
            let rows = drawn(&held(plus(told_as_dropped(dropped))), "p", &[]);
            let ids: Vec<&str> = rows.iter().map(|row| row.id.as_str()).collect();
            let [first, second, third] = dropped;
            let order = ["main", "owner", "talk", first, second, third];
            assert_eq!(ids[..order.len()], order);
        }
    }

    #[test]
    fn a_waiting_thread_that_is_dropped_again_stands_where_it_was_dropped() {
        let store = held(plus([waiting(
            "a",
            &json!({"folderId": "repo", "order": 0}),
        )]));
        let placing = Placing {
            row: "a".into(),
            under: "notes".into(),
            parent: "notes".into(),
            index: 0,
            following: Vec::new(),
        };
        let (slots, icons) = (SlotStore::default(), IconCache::default());
        let decor = Decor::new(("p", &slots, &icons), BTreeSet::new());
        let rows = of(&store, (&[], &[&placing]), &decor);
        let at = |id: &str| rows.iter().position(|row| row.id.as_str() == id);
        assert_eq!(at("a"), at("notes").map(|notes| notes + 1));
    }

    #[test]
    fn a_thread_that_holds_its_folder_keeps_it_while_it_waits() {
        let still = drawn(&held(worktree_and_threads()), "p", &[]);
        let owner = json!({"thread": "owner", "folderId": "wt", "title": "Fix it",
            "state": "running", "movingTo": {"folderId": "notes", "order": 0}});
        let rows = drawn(&held(plus([thread_row(owner)])), "p", &[]);
        assert_eq!(lines(&rows), lines(&still));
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

    fn another_space_frames() -> Vec<Frame> {
        plus([thread_row(json!({"thread": "far", "spaceId": "q"}))])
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
            following: Vec::new(),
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
