use std::collections::HashMap;

use sidebar::{Place, Row, RowKind};

use crate::model::live::Entities;
use crate::model::live::PendingRow;
use crate::model::sidebar::reads::owner_of::is_owned;
use crate::model::sidebar::rows::appearance::decor::Decor;
use crate::model::sidebar::rows::appearance::look::{
    activity_of, attention_of, label_of, move_label, nesting_of, title_of, titling_of,
};
use crate::model::sidebar::rows::emission::row_decoration::decorate;
use crate::model::sidebar::rows::forest::ItemKind;
use crate::model::sidebar::rows::forest::Tree;
use crate::model::sidebar::rows::spaces::pending::operation_shown;
use crate::slots::{Target, TargetKind};

pub(crate) struct Emitter<'a> {
    pub(crate) store: &'a Entities,
    pub(crate) pending: &'a [PendingRow],
    pub(crate) owners: &'a HashMap<String, String>,
    pub(crate) decor: &'a Decor<'a>,
}

impl Emitter<'_> {
    pub(crate) fn rows(
        &self,
        trees: &[Tree],
        depth: u8,
    ) -> Vec<Row> {
        trees
            .iter()
            .flat_map(|tree| self.subtree(tree, depth))
            .collect()
    }

    fn subtree(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Vec<Row> {
        let mut row = self.row(tree, depth);
        row.nesting = nesting_of(&tree.children);
        let mut rows = vec![row];
        rows.extend(self.rows(&tree.children, depth.saturating_add(1)));
        rows
    }

    fn row(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        match tree.kind {
            ItemKind::Folder => self.folder(tree, depth),
            ItemKind::Owned => self.owned_or_folder(tree, depth),
            ItemKind::Chat => self.chat(tree, depth),
        }
    }

    fn folder(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        let held = self.store.folders.get(&tree.id);
        if let Some(folder) = held.filter(|folder| is_owned(folder)) {
            return self.owned(folder, depth);
        }
        let label = held.map(label_of);
        let mut row = Row::new(
            tree.id.as_str(),
            RowKind::Folder,
            depth,
            label.unwrap_or_default(),
        );
        let targets = [Target::new(TargetKind::Folder, &tree.id)];
        self.decorated(&mut row, &targets);
        if let Some(folder) = held {
            self.decor.offer_retry(&mut row.actions, (folder, &targets));
        }
        row.owner_off = self.off_owner_of(&tree.id);
        row.greyed = self.inside_off_view(&tree.id);
        row
    }

    fn chat(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        let Some(thread) = self.store.threads.get(&tree.id) else {
            return self.operation(tree, depth);
        };
        let mut row = Row::new(
            tree.id.as_str(),
            RowKind::Chat,
            depth,
            title_of(&thread.title),
        );
        row.titling = titling_of(&thread.title);
        row.activity = activity_of(Some(thread));
        row.attention = attention_of(Some(thread));
        row.made.clone_from(&thread.created_at);
        row.pending_move = move_label(self.store, thread);
        let pending = self.pending_for(&tree.id);
        row.operation = pending.map(|row| operation_shown(self.store, row));
        self.decorated(&mut row, &[Target::new(TargetKind::Thread, &tree.id)]);
        row.owner_off = self.off_owner_of(&thread.folder_id);
        row.greyed = self.inside_off_view(&thread.folder_id);
        row
    }
    pub(crate) fn pending_for(
        &self,
        thread: &str,
    ) -> Option<&PendingRow> {
        self.pending.iter().find(|row| row.id == thread)
    }
    pub(crate) fn decorated(
        &self,
        row: &mut Row,
        targets: &[Target],
    ) {
        decorate(row, targets, self.decor);
    }

    fn owned_or_folder(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        match self.store.folders.get(&tree.id) {
            Some(folder) => self.owned(folder, depth),
            None => self.folder(tree, depth),
        }
    }

    fn operation(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        let pending = self.pending_for(&tree.id);
        let label = pending.map_or("", |row| row.label.as_str());
        let mut row = Row::new(tree.id.as_str(), RowKind::Chat, depth, label);
        row.operation = pending.map(|row| operation_shown(self.store, row));
        row.place = Place::Waiting;
        row
    }
}

#[cfg(test)]
mod tests {
    use std::collections::{BTreeSet, HashMap};

    use daemonapi::Frame;
    use serde_json::json;
    use sidebar::{Activity, Nesting, Titling};

    use super::*;
    use crate::model::live::IconCache;
    use crate::model::sidebar::rows::appearance::look::UNTITLED_CHAT;
    use crate::model::sidebar::rows::forest::SiblingKey;
    use crate::slots::SlotStore;
    use sidebar::OperationPhase;

    fn put(
        store: &mut Entities,
        (kind, id): (&str, &str),
        data: serde_json::Value,
    ) {
        store.apply(Frame::Entity {
            scope: "spaces".into(),
            kind: kind.into(),
            id: id.into(),
            v: 1,
            data: Some(data),
            gone: false,
        });
    }

    fn store() -> Entities {
        let mut store = Entities::default();
        let rows = [
            (
                "folder",
                "f",
                json!({"id": "f", "style": {"label": "Stuff"}}),
            ),
            (
                "folder",
                "w",
                json!({"id": "w", "parentId": "f", "forThread": "owner", "ownerKey": "wt",
                    "style": {"label": "feat"}}),
            ),
            (
                "thread",
                "owner",
                json!({"thread": "owner", "title": "Fix it"}),
            ),
            (
                "thread",
                "blank",
                json!({"thread": "blank", "pendingMove": "wt"}),
            ),
        ];
        for (kind, id, data) in rows {
            put(&mut store, (kind, id), data);
        }
        store
    }

    fn node(
        id: &str,
        kind: ItemKind,
        children: Vec<Tree>,
    ) -> Tree {
        Tree {
            id: id.into(),
            kind,
            key: SiblingKey::default(),
            children,
        }
    }

    fn emit(
        store: &Entities,
        pending: &[PendingRow],
        owners: &HashMap<String, String>,
        trees: &[Tree],
    ) -> Vec<Row> {
        let slots = SlotStore::default();
        let icons = IconCache::default();
        let decor = Decor::new(("p", &slots, &icons), BTreeSet::new());
        Emitter {
            store,
            pending,
            owners,
            decor: &decor,
        }
        .rows(trees, 0)
    }

    type Line<'a> = (&'a str, RowKind, u8, &'a str);

    fn rows_carry_kind_label_depth_state_and_nesting() {
        let store = store();
        let owners = HashMap::from([("w".to_owned(), "owner".to_owned())]);
        let trees = [node(
            "f",
            ItemKind::Folder,
            vec![node(
                "w",
                ItemKind::Owned,
                vec![node("blank", ItemKind::Chat, vec![])],
            )],
        )];
        let rows = emit(&store, &[], &owners, &trees);
        let summary: Vec<Line<'_>> = rows
            .iter()
            .map(|row| (row.id.as_str(), row.kind, row.depth, row.label.as_str()))
            .collect();
        assert_eq!(
            summary,
            [
                ("f", RowKind::Folder, 0, "Stuff"),
                ("owner", RowKind::Chat, 1, "Fix it"),
                ("blank", RowKind::Chat, 2, UNTITLED_CHAT),
            ]
        );
        assert_eq!(rows[0].nesting, Nesting::Parent);
        assert_eq!(rows[1].activity, Activity::Idle);
        assert_eq!(rows[2].titling, Titling::Provisional);
        assert_eq!(rows[2].pending_move.as_deref(), Some("feat"));
    }

    fn an_unknown_chat_is_an_operation_row_with_its_failure() {
        let pending = [PendingRow {
            id: "c".into(),
            label: "New thread".into(),
            project: "p".into(),
            parent: String::new(),
            failure: Some("no provider".into()),
            operation: None,
        }];
        let rows = emit(
            &Entities::default(),
            &pending,
            &HashMap::new(),
            &[node("c", ItemKind::Chat, vec![])],
        );
        assert_eq!(
            rows[0].operation.as_ref().map(|op| op.phase.clone()),
            Some(OperationPhase::Failed {
                reason: "no provider".into()
            })
        );
    }

    #[test]
    fn a_thread_says_when_it_was_made() {
        let mut store = Entities::default();
        let made = "2026-01-02T00:00:00Z";
        put(
            &mut store,
            ("thread", "c"),
            json!({"thread": "c", "createdAt": made}),
        );
        let trees = [node("c", ItemKind::Chat, vec![])];
        let rows = emit(&store, &[], &HashMap::new(), &trees);
        assert_eq!(rows[0].made, made);
    }

    fn marked(thread: serde_json::Value) -> (bool, Option<String>) {
        let mut store = Entities::default();
        let owned = json!({"id": "o", "owner": "git", "style": {"view": "board"}});
        put(&mut store, ("folder", "o"), owned);
        put(&mut store, ("thread", "c"), thread);
        let (slots, icons) = (SlotStore::default(), IconCache::default());
        let off = BTreeSet::from(["git".to_owned()]);
        let decor = Decor::new(("p", &slots, &icons), off);
        let emitter = Emitter {
            store: &store,
            pending: &[],
            owners: &HashMap::new(),
            decor: &decor,
        };
        let row = emitter
            .rows(&[node("c", ItemKind::Chat, vec![])], 0)
            .remove(0);
        (row.greyed, row.owner_off)
    }

    fn a_thread_reads_the_off_extension_from_the_folder_it_is_in_not_from_its_parent_thread() {
        let inside = json!({"thread": "c", "folderId": "o", "parentThreadId": "top"});
        let outside = json!({"thread": "c", "parentThreadId": "o"});
        let found = [inside, outside].map(marked);
        assert_eq!(found, [(true, Some("git".to_owned())), (false, None)]);
    }

    fn a_users_folder_reads_the_off_extension_it_lies_in_and_stays_the_users() {
        let mut store = Entities::default();
        let folders = [
            ("o", json!({"id": "o", "owner": "git"})),
            ("u", json!({"id": "u", "parentId": "o"})),
            ("deep", json!({"id": "deep", "parentId": "u"})),
            ("mine", json!({"id": "mine"})),
        ];
        for (id, data) in folders {
            put(&mut store, ("folder", id), data);
        }
        let (slots, icons) = (SlotStore::default(), IconCache::default());
        let off = BTreeSet::from(["git".to_owned()]);
        let decor = Decor::new(("p", &slots, &icons), off);
        let emitter = Emitter {
            store: &store,
            pending: &[],
            owners: &HashMap::new(),
            decor: &decor,
        };
        let cases = [("u", Some("git")), ("deep", Some("git")), ("mine", None)];
        for (id, expected) in cases {
            let row = emitter
                .rows(&[node(id, ItemKind::Folder, vec![])], 0)
                .remove(0);
            assert_eq!(
                (row.owner, row.owner_off.as_deref()),
                (None, expected),
                "{id}"
            );
        }
    }

    fn a_busy_folder_says_how_far_its_operation_is() {
        let mut store = Entities::default();
        let folder =
            json!({"id": "w", "owner": "git", "state": {"kind": "busy", "operation": "op"}});
        put(&mut store, ("folder", "w"), folder);
        let operation = json!({"id": "op", "state": "running", "progress": {"percent": 7}});
        put(&mut store, ("operation", "op"), operation);
        let rows = emit(
            &store,
            &[],
            &HashMap::new(),
            &[node("w", ItemKind::Owned, vec![])],
        );
        let detail = rows[0]
            .operation
            .as_ref()
            .and_then(|op| op.detail.as_deref());
        assert_eq!(detail, Some("7%"));
    }

    fn an_extensions_folder_without_a_thread_keeps_its_owner_and_the_view_it_is_entered_by() {
        let mut store = Entities::default();
        let style = json!({"label": "Board", "view": "board"});
        let folder = json!({"id": "b", "owner": "workflow", "style": style});
        put(&mut store, ("folder", "b"), folder);
        let rows = emit(
            &store,
            &[],
            &HashMap::new(),
            &[node("b", ItemKind::Folder, vec![])],
        );
        let row = &rows[0];
        assert_eq!(
            (
                row.kind,
                row.label.as_str(),
                row.owner.as_deref(),
                row.view.as_deref()
            ),
            (RowKind::Folder, "Board", Some("workflow"), Some("board"))
        );
    }

    const CASES: [fn(); 6] = [
        an_extensions_folder_without_a_thread_keeps_its_owner_and_the_view_it_is_entered_by,
        a_busy_folder_says_how_far_its_operation_is,
        a_users_folder_reads_the_off_extension_it_lies_in_and_stays_the_users,
        rows_carry_kind_label_depth_state_and_nesting,
        an_unknown_chat_is_an_operation_row_with_its_failure,
        a_thread_reads_the_off_extension_from_the_folder_it_is_in_not_from_its_parent_thread,
    ];

    #[test]
    fn rows_are_emitted_as_their_records_say() {
        for case in CASES {
            case();
        }
    }
}
