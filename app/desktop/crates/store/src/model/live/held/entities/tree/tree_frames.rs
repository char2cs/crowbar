use crate::model::live::held::entities::Entities;
use crate::model::live::held::entities::entity_change::EntityChange;
use crate::model::live::held::entities::entity_kind::EntityKind;
use crate::model::live::held::entities::tree::tree_scopes::{is_tree_scope, tree_scope};

impl Entities {
    pub(crate) fn hold_in_tree(
        &mut self,
        change: &EntityChange,
    ) {
        if !is_tree_scope(&change.scope) {
            return;
        }
        let key = (change.kind, change.id.clone());
        if change.gone {
            return self.trees.release(&change.scope, &key);
        }
        self.trees.hold(&change.scope, key);
    }

    pub(crate) fn mark_fresh(
        &mut self,
        kind: EntityKind,
        id: &str,
    ) {
        if let Some(fresh) = self.fresh.as_mut() {
            fresh.insert((kind, id.to_owned()));
        }
    }

    pub(crate) fn tree_synced(
        &mut self,
        scope: &str,
    ) {
        let (threads, rest): (Vec<_>, Vec<_>) = self
            .trees
            .land(scope)
            .into_iter()
            .partition(|(kind, _)| *kind == EntityKind::Thread);
        self.prune_threads(|row| !threads.iter().any(|(_, id)| *id == row.thread));
        for (kind, id) in rest {
            self.forget(kind, &id);
        }
    }

    pub(crate) fn tree_landed(
        &self,
        space: &str,
    ) -> bool {
        self.trees.has_landed(&tree_scope(space))
    }

    pub(crate) fn tree_closed(
        &mut self,
        scope: &str,
    ) {
        self.trees.reopen(scope);
    }

    pub(crate) fn forget(
        &mut self,
        kind: EntityKind,
        id: &str,
    ) {
        match kind {
            EntityKind::Space => self.forget_space(id),
            EntityKind::Folder => self.folders.remove(id),
            EntityKind::Thread => self.forget_thread(id),
            EntityKind::Operation => self.operations.remove(id),
            EntityKind::Presence => self.presence.remove(id),
        }
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use serde_json::{Value, json};

    use super::*;

    fn tree_row(
        kind: &str,
        id: &str,
        data: Value,
    ) -> Frame {
        Frame::Entity {
            scope: "space:s".into(),
            kind: kind.into(),
            id: id.into(),
            v: 0,
            data: Some(data),
            gone: false,
        }
    }

    fn tree_synced() -> Frame {
        Frame::Synced {
            scope: "space:s".into(),
            unread: Vec::new(),
        }
    }

    fn tree_closed() -> Frame {
        Frame::Closed {
            scope: "space:s".into(),
            reason: "resync".into(),
            problem: None,
        }
    }

    fn tree_seen(store: &Entities) -> String {
        let folders: Vec<String> = store
            .folders
            .values()
            .map(|folder| format!("{}:{}:{:?}", folder.id, folder.owner, folder.state.kind))
            .collect();
        let threads: Vec<String> = store
            .threads
            .values()
            .map(|thread| format!("{}@{}", thread.thread, thread.folder_id))
            .collect();
        format!("folders={folders:?} threads={threads:?}")
    }

    fn first_snapshot(store: &mut Entities) {
        let folder = json!({
            "id": "f", "spaceId": "s", "owner": "git", "ownerKey": "repo:/r", "path": "/r",
            "style": {"icon": "x", "titleFrom": "label", "font": "mono", "label": "L", "subtext": "S", "view": "v"},
            "state": {"kind": "busy", "operation": "op"},
            "forThread": "t", "rev": 3,
            "writeDeny": {"denied": true, "reason": "locked"}
        });
        store.apply(tree_row("folder", "f", folder));
        store.apply(tree_row("folder", "old", json!({"id": "old"})));
        let placed = json!({"thread": "t", "folderId": "f", "parentThreadId": "p", "order": 2});
        store.apply(tree_row("thread", "t", placed));
        store.apply(tree_synced());
    }

    fn delta_after_snapshot(store: &mut Entities) {
        first_snapshot(store);
        store.apply(tree_row("thread", "u", json!({"thread": "u"})));
        store.apply(Frame::Entity {
            scope: "space:s".into(),
            kind: "folder".into(),
            id: "old".into(),
            v: 0,
            data: None,
            gone: true,
        });
    }

    fn second_snapshot(store: &mut Entities) {
        first_snapshot(store);
        store.apply(tree_closed());
        store.apply(tree_row("folder", "f", json!({"id": "f", "owner": "git"})));
        store.apply(tree_synced());
    }

    fn other_space_sync(store: &mut Entities) {
        store.apply(tree_row("folder", "f", json!({"id": "f"})));
        store.apply(Frame::Synced {
            scope: "space:other".into(),
            unread: Vec::new(),
        });
        store.apply(tree_synced());
    }

    fn left_with_its_folder() -> Option<std::path::PathBuf> {
        let mut store = Entities::default();
        let folder = json!({"id": "f", "spaceId": "s", "path": "/branch", "forThread": "t"});
        store.apply(tree_row("folder", "f", folder));
        let placed = json!({"thread": "t", "spaceId": "s", "folderId": "f"});
        store.apply(tree_row("thread", "t", placed));
        store.apply(tree_synced());
        store.apply(tree_closed());
        store.apply(tree_synced());
        store.departed_root("t")?.clone()
    }

    #[test]
    fn a_thread_a_snapshot_drops_with_its_folder_keeps_that_folder() {
        for _ in 0..32 {
            assert_eq!(left_with_its_folder(), Some("/branch".into()));
        }
    }

    #[test]
    fn a_thread_frame_carries_the_title_and_running_state_the_sidebar_draws() {
        let mut store = Entities::default();
        let frame = |state: &str| json!({"thread": "t", "spaceId": "s", "folderId": "f", "title": "count to ten", "state": state});
        let drawn = |store: &Entities| {
            let thread = store.threads.get("t").unwrap();
            (
                thread.title.clone(),
                thread.is_running(),
                thread.space_id.clone(),
            )
        };
        store.apply(tree_row("thread", "t", frame("running")));
        let running = drawn(&store);
        store.apply(tree_row("thread", "t", frame("ready")));
        let ready = drawn(&store);
        store.apply(Frame::Entity {
            scope: "space:s".into(),
            kind: "thread".into(),
            id: "t".into(),
            v: 0,
            data: None,
            gone: true,
        });

        assert_eq!(running, ("count to ten".to_owned(), true, "s".to_owned()));
        assert_eq!(ready, ("count to ten".to_owned(), false, "s".to_owned()));
        assert!(store.threads.get("t").is_none());
    }

    #[test]
    fn the_space_tree_is_held_as_the_engine_sent_it() {
        let mut store = Entities::default();
        first_snapshot(&mut store);
        let folder = store.folders.get("f").unwrap();
        let style = &folder.style;
        let held = (
            style.title_from.as_str(),
            style.view.as_str(),
            folder.path.as_str(),
        );
        assert_eq!(held, ("label", "v", "/r"));
        let own = (
            folder.owner_key.as_str(),
            folder.state.operation.as_str(),
            folder.for_thread.as_str(),
        );
        assert_eq!(own, ("repo:/r", "op", "t"));
        let rules = (folder.rev, folder.write_deny.reason.as_str());
        assert_eq!(rules, (3, "locked"));
        let thread = store.threads.get("t").unwrap();
        assert_eq!(thread.parent_thread_id, "p");
        assert_eq!(thread.order, 2);
    }

    #[test]
    fn deltas_continue_the_snapshot_and_a_new_snapshot_replaces_it() {
        type Play = fn(&mut Entities);
        let cases: [(&str, Play, &str); 3] = [
            (
                "deltas upsert and remove after the sync",
                delta_after_snapshot,
                r#"folders=["f:git:Busy"] threads=["t@f", "u@"]"#,
            ),
            (
                "a closed scope lands its next snapshot over the old one",
                second_snapshot,
                r#"folders=["f:git:Ready"] threads=[]"#,
            ),
            (
                "another space's sync leaves this tree alone",
                other_space_sync,
                r#"folders=["f::Ready"] threads=[]"#,
            ),
        ];
        for (name, play, expected) in cases {
            let mut store = Entities::default();
            play(&mut store);
            assert_eq!(tree_seen(&store), expected, "{name}");
        }
    }
}
