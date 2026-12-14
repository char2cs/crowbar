use daemonapi::Frame;
use serde_json::Value;

use crate::live::held::entities::{CHAT, Entities, FOLDER, THREAD, ThreadRecord, put};

const TREE_SCOPE_PREFIX: &str = "space:";

pub(super) fn is_tree_scope(scope: &str) -> bool {
    scope.starts_with(TREE_SCOPE_PREFIX)
}

impl Entities {
    pub(super) fn tree_entity(
        &mut self,
        frame: Frame,
    ) {
        let Frame::Entity {
            scope,
            kind,
            id,
            v,
            data,
            gone,
        } = frame
        else {
            return;
        };
        if kind != FOLDER && kind != THREAD {
            return;
        }
        if gone {
            self.trees.release(&scope, &(kind.clone(), id.clone()));
            return self.forget_tree_row(&kind, &id);
        }
        self.trees.hold(&scope, (kind.clone(), id.clone()));
        let Some(data) = data else {
            return;
        };
        match kind.as_str() {
            FOLDER => put(&mut self.folders, (&id, v), data),
            _ => self.put_thread(&id, v, data),
        }
    }

    fn put_thread(
        &mut self,
        id: &str,
        version: u64,
        data: Value,
    ) {
        let Ok(thread) = serde_json::from_value::<ThreadRecord>(data) else {
            tracing::warn!(id, "a thread frame did not parse and was skipped");
            return;
        };
        if !thread.state.is_empty() {
            self.draw_chat(id, version, &thread);
        }
        self.threads.put(id, version, thread);
    }

    pub(super) fn mark_fresh(
        &mut self,
        kind: &str,
        id: &str,
    ) {
        if let Some(fresh) = self.fresh.as_mut() {
            fresh.insert(format!("{kind}:{id}"));
        }
    }

    fn draw_chat(
        &mut self,
        id: &str,
        version: u64,
        thread: &ThreadRecord,
    ) {
        self.mark_fresh(CHAT, id);
        self.chats.put(id, version, thread.chat());
    }

    pub(super) fn tree_synced(
        &mut self,
        scope: &str,
    ) {
        for (kind, id) in self.trees.land(scope) {
            self.forget_tree_row(&kind, &id);
        }
    }

    pub(super) fn tree_closed(
        &mut self,
        scope: &str,
    ) {
        self.trees.reopen(scope);
    }

    fn forget_tree_row(
        &mut self,
        kind: &str,
        id: &str,
    ) {
        if kind == FOLDER {
            return self.folders.remove(id);
        }
        let drawn = self
            .threads
            .get(id)
            .is_some_and(|row| !row.state.is_empty());
        self.threads.remove(id);
        if drawn {
            self.forget_chat(id);
        }
    }
}

#[cfg(test)]
mod tests {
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

    #[test]
    fn a_thread_frame_carries_the_title_and_working_state_the_sidebar_draws() {
        let mut store = Entities::default();
        let frame = |state: &str| json!({"thread": "t", "spaceId": "s", "folderId": "f", "title": "count to ten", "state": state});
        let drawn = |store: &Entities| {
            let chat = store.chats.get("t").unwrap();
            (
                chat.title.clone(),
                chat.working.is_on(),
                chat.project_id.clone(),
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
        assert!(store.chats.get("t").is_none());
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

    #[test]
    fn only_a_spaces_scope_carries_a_tree() {
        let cases = [
            ("space:s", true),
            ("spaces", false),
            ("files:w", false),
            ("", false),
        ];
        for (scope, expected) in cases {
            assert_eq!(is_tree_scope(scope), expected, "{scope}");
        }
    }
}
