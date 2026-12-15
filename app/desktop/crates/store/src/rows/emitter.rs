use std::collections::HashMap;

use sidebar::{Operation, OperationPhase, Row, RowKind, Worktree};

use crate::live::Entities;
use crate::live::PendingRow;
use crate::rows::decor::Decor;
use crate::rows::forest::ItemKind;
use crate::rows::forest::Tree;
use crate::rows::look::{
    activity_of, branch_titling_of, lock_of, nesting_of, title_of, titling_of,
};
use crate::rows::owned_row::label_of;
use crate::rows::row_decoration::decorate;
use crate::rows::workspace_view;
use crate::slots::{Target, TargetKind};

pub(crate) struct Emitter<'a> {
    pub(crate) store: &'a Entities,
    pub(crate) pending: &'a [PendingRow],
    pub(crate) owners: &'a HashMap<String, String>,
    pub(crate) folders: Worktree,
    pub(crate) threads: Worktree,
    pub(crate) repos: &'a HashMap<String, Vec<Row>>,
    pub(crate) decor: Option<&'a Decor<'a>>,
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
        if tree.kind == ItemKind::Repo {
            return self.repository(&tree.id, depth);
        }
        let mut row = self.row(tree, depth);
        row.nesting = nesting_of(&tree.children);
        let mut rows = vec![row];
        rows.extend(self.rows(&tree.children, depth.saturating_add(1)));
        rows
    }

    fn repository(
        &self,
        repo: &str,
        depth: u8,
    ) -> Vec<Row> {
        let block = self.repos.get(repo).into_iter().flatten();
        block
            .map(|row| {
                let mut row = row.clone();
                row.depth = row.depth.saturating_add(depth);
                row
            })
            .collect()
    }

    fn row(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        match tree.kind {
            ItemKind::Folder => self.folder(tree, depth),
            ItemKind::Workspace => self.branch(tree, depth),
            ItemKind::Chat | ItemKind::Repo => self.chat(tree, depth),
        }
    }

    fn folder(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        let label = self.store.folders.get(&tree.id).map(label_of);
        let mut row = Row::new(
            tree.id.as_str(),
            RowKind::Folder,
            depth,
            label.unwrap_or_default(),
        );
        row.worktree = self.folders;
        self.decorated(&mut row, &[Target::new(TargetKind::Folder, &tree.id)]);
        row.greyed = self.inside_off_view(&tree.id);
        row
    }

    fn chat(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        let Some(chat) = self.store.chats.get(&tree.id) else {
            return self.operation(tree, depth);
        };
        let mut row = Row::new(
            tree.id.as_str(),
            RowKind::Chat,
            depth,
            title_of(&chat.title),
        );
        row.titling = titling_of(&chat.title);
        row.activity = activity_of(chat.working);
        row.worktree = self.threads;
        row.pending_move = chat.pending_move.as_ref().map(|moved| moved.label.clone());
        self.decorated(&mut row, &[Target::new(TargetKind::Thread, &tree.id)]);
        row.owner_off = self.off_owner_of(&chat.parent_id);
        row.greyed = self.inside_off_view(&chat.parent_id);
        row
    }

    pub(crate) fn decorated(
        &self,
        row: &mut Row,
        targets: &[Target],
    ) {
        if let Some(decor) = self.decor {
            decorate(row, targets, decor);
        }
    }

    fn branch(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        if let Some(folder) = self.store.folders.get(&tree.id) {
            return self.owned(folder, depth);
        }
        let Some(ws) = self.store.workspaces.get(&tree.id) else {
            return Row::new(tree.id.as_str(), RowKind::Branch, depth, "");
        };
        let owner = self.owners.get(&ws.id).filter(|id| !id.is_empty());
        let chat = owner.and_then(|id| self.store.chats.get(id));
        let locked = workspace_view::is_locked(ws);
        let (label, titling) = match chat {
            Some(chat) if !locked => (title_of(&chat.title), titling_of(&chat.title)),
            _ => (ws.branch.as_str(), branch_titling_of(&ws.branch)),
        };
        let id = owner.map_or(ws.id.as_str(), String::as_str);
        let mut row = Row::new(id, RowKind::Branch, depth, label);
        row.titling = titling;
        row.activity = activity_of(chat.map_or_default(|chat| chat.working));
        row.worktree_activity = activity_of(ws.working);
        row.lock = lock_of(ws);
        row.worktree = Worktree::Owned;
        row.workspace = Some(workspace_view::landed(ws));
        row
    }

    fn operation(
        &self,
        tree: &Tree,
        depth: u8,
    ) -> Row {
        let pending = self.pending.iter().find(|row| row.id == tree.id);
        let label = pending.map_or("", |row| row.label.as_str());
        let mut row = Row::new(tree.id.as_str(), RowKind::Chat, depth, label);
        let phase = match pending.and_then(|row| row.failure.clone()) {
            Some(reason) => OperationPhase::Failed { reason },
            None => OperationPhase::Running,
        };
        row.operation = Some(Operation {
            label: label.to_owned(),
            phase,
        });
        row
    }
}

#[cfg(test)]
mod tests {
    use std::collections::HashMap;

    use serde_json::json;

    use sidebar::{Activity, Nesting, Titling};

    use super::*;
    use daemonapi::Frame;

    use crate::rows::forest::Tree;
    use crate::rows::look::UNTITLED_CHAT;

    fn store() -> Entities {
        let mut store = Entities::default();
        let rows = [
            (
                "workspace",
                "w",
                json!({"id": "w", "branch": "feat", "working": true, "status": "pr-open", "added": 3, "deleted": 1}),
            ),
            ("chat", "owner", json!({"id": "owner", "title": "Fix it"})),
            (
                "chat",
                "blank",
                json!({"id": "blank", "pendingMove": {"label": "feat"}}),
            ),
            ("folder", "f", json!({"id": "f", "name": "Stuff"})),
        ];
        for (kind, id, data) in rows {
            put(&mut store, (kind, id), data);
        }
        store
    }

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

    fn node(
        id: &str,
        kind: ItemKind,
        children: Vec<Tree>,
    ) -> Tree {
        Tree {
            id: id.into(),
            kind,
            key: crate::rows::forest::SiblingKey::default(),
            children,
        }
    }

    type Line<'a> = (&'a str, RowKind, u8, &'a str);

    fn folder_with_a_branch() -> [Tree; 1] {
        [node(
            "f",
            ItemKind::Folder,
            vec![node(
                "w",
                ItemKind::Workspace,
                vec![node("blank", ItemKind::Chat, vec![])],
            )],
        )]
    }

    #[test]
    fn rows_carry_kind_label_depth_state_and_nesting() {
        let store = store();
        let owners = HashMap::from([("w".to_owned(), "owner".to_owned())]);
        let emitter = Emitter {
            store: &store,
            pending: &[],
            owners: &owners,
            folders: Worktree::Owned,
            threads: Worktree::Shared,
            repos: &HashMap::new(),
            decor: None,
        };
        let trees = folder_with_a_branch();
        let rows = emitter.rows(&trees, 0);
        let summary: Vec<Line<'_>> = rows
            .iter()
            .map(|row| (row.id.as_str(), row.kind, row.depth, row.label.as_str()))
            .collect();
        assert_eq!(
            summary,
            [
                ("f", RowKind::Folder, 0, "Stuff"),
                ("owner", RowKind::Branch, 1, "Fix it"),
                ("blank", RowKind::Chat, 2, UNTITLED_CHAT),
            ]
        );
        let forks = (rows[0].nesting, rows[0].worktree);
        assert_eq!(forks, (Nesting::Parent, Worktree::Owned), "forks");
        assert_eq!(rows[1].activity, Activity::Idle);
        assert_eq!(rows[2].titling, Titling::Provisional);
        assert_eq!(rows[2].pending_move.as_deref(), Some("feat"));
        let landed = rows[1].workspace.as_ref().unwrap();
        assert_eq!(
            (landed.added, landed.deleted, landed.branch.as_str()),
            (3, 1, "feat")
        );
    }

    fn a_branch_row_works_only_while_its_own_chat_does() {
        let cases = [
            ((true, false), Activity::Idle),
            ((false, true), Activity::Working),
        ];
        for ((tree, own), activity) in cases {
            let mut store = Entities::default();
            let branch = json!({"id": "w", "branch": "feat", "working": tree});
            put(&mut store, ("workspace", "w"), branch);
            let chat = json!({"id": "owner", "working": own});
            put(&mut store, ("chat", "owner"), chat);
            let row = branch_row(&store);
            assert_eq!(row.activity, activity, "{tree} {own}");
            let busy = [Activity::Idle, Activity::Working][usize::from(tree)];
            assert_eq!(row.worktree_activity, busy, "{tree} {own}");
        }
    }

    fn branch_row(store: &Entities) -> Row {
        let owners = HashMap::from([("w".to_owned(), "owner".to_owned())]);
        let emitter = Emitter {
            store,
            pending: &[],
            owners: &owners,
            folders: Worktree::Owned,
            threads: Worktree::Shared,
            repos: &HashMap::new(),
            decor: None,
        };
        let mut rows = emitter.rows(&[node("w", ItemKind::Workspace, vec![])], 0);
        rows.remove(0)
    }

    fn an_unknown_chat_is_an_operation_row_with_its_failure() {
        let store = Entities::default();
        let owners = HashMap::new();
        let pending = [PendingRow {
            id: "c".into(),
            label: "New thread".into(),
            project: "p".into(),
            scope: String::new(),
            parent: String::new(),
            failure: Some("no provider".into()),
            operation: None,
        }];
        let emitter = Emitter {
            store: &store,
            pending: &pending,
            owners: &owners,
            folders: Worktree::Shared,
            threads: Worktree::Shared,
            repos: &HashMap::new(),
            decor: None,
        };
        let rows = emitter.rows(&[node("c", ItemKind::Chat, vec![])], 0);
        assert_eq!(
            rows[0].operation.as_ref().map(|op| op.phase.clone()),
            Some(OperationPhase::Failed {
                reason: "no provider".into()
            })
        );
    }

    const CASES: [fn(); 2] = [
        a_branch_row_works_only_while_its_own_chat_does,
        an_unknown_chat_is_an_operation_row_with_its_failure,
    ];

    #[test]
    fn special_rows_read_their_records() {
        for case in CASES {
            case();
        }
    }
}
