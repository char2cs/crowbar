use std::path::Path;

use crate::model::live::held::entities::tree::tree_scopes::tree_scope;
use crate::model::live::held::entities::{Entities, ThreadRecord};
use crate::model::live::thread_folder::root_of;

impl Entities {
    pub(crate) fn take_departed(&mut self) -> Vec<String> {
        std::mem::take(&mut self.departed)
    }

    pub(crate) fn take_departed_spaces(&mut self) -> Vec<String> {
        std::mem::take(&mut self.departed_spaces)
    }

    pub(crate) fn departed_root(
        &self,
        thread: &str,
    ) -> Option<Option<&Path>> {
        self.departed_roots.get(thread).map(Option::as_deref)
    }

    fn keep_root(
        &mut self,
        thread: &str,
    ) {
        let root = root_of(self, thread);
        self.departed_roots.insert(thread.to_owned(), root);
    }

    pub(crate) fn depart_all(&mut self) -> (Vec<String>, Vec<String>) {
        self.prune_spaces(|_| false);
        self.prune_threads(|_| false);
        (self.take_departed(), self.take_departed_spaces())
    }

    pub(crate) fn forget_space(
        &mut self,
        id: &str,
    ) {
        if self.spaces.get(id).is_none() {
            return;
        }
        self.spaces.remove(id);
        self.drop_space_tree(id);
    }

    pub(crate) fn prune_spaces(
        &mut self,
        kept: impl Fn(&str) -> bool,
    ) {
        let mut gone = Vec::new();
        self.spaces.retain(|id, _| {
            let keep = kept(id);
            gone.extend((!keep).then(|| id.to_owned()));
            keep
        });
        for id in gone {
            self.drop_space_tree(&id);
        }
    }

    pub(crate) fn forget_thread(
        &mut self,
        id: &str,
    ) {
        if self.threads.get(id).is_some() {
            self.departed.push(id.to_owned());
            self.keep_root(id);
        }
        self.threads.remove(id);
    }

    fn drop_space_tree(
        &mut self,
        space: &str,
    ) {
        self.departed_spaces.push(space.to_owned());
        self.prune_threads(|thread| thread.space_id != space);
        self.folders.retain(|_, folder| folder.space_id != space);
        self.trees.forget(&tree_scope(space));
    }

    fn prune_threads(
        &mut self,
        kept: impl Fn(&ThreadRecord) -> bool,
    ) {
        let leaving = self.threads.values().filter(|row| !kept(row));
        let leaving: Vec<String> = leaving.map(|row| row.thread.clone()).collect();
        for thread in &leaving {
            self.keep_root(thread);
        }
        let departed = &mut self.departed;
        self.threads.retain(|id, row| {
            let keep = kept(row);
            departed.extend((!keep).then(|| id.to_owned()));
            keep
        });
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use super::*;

    const THREAD: &str = r#"{"t":"entity","scope":"space:p","kind":"thread","id":"c","v":1,"data":{"thread":"c","spaceId":"p"}}"#;
    const NEWER: &str = r#"{"t":"entity","scope":"space:p","kind":"thread","id":"c","v":2,"data":{"thread":"c","spaceId":"p"}}"#;
    const GONE: &str =
        r#"{"t":"entity","scope":"space:p","kind":"thread","id":"c","v":3,"gone":true}"#;
    const UNKNOWN_GONE: &str =
        r#"{"t":"entity","scope":"space:p","kind":"thread","id":"x","v":1,"gone":true}"#;
    const TREE_SYNCED: &str = r#"{"t":"synced","scope":"space:p"}"#;
    const TREE_CLOSED: &str = r#"{"t":"closed","scope":"space:p","reason":"resync"}"#;
    const SPACE: &str = r#"{"t":"entity","scope":"spaces","kind":"space","id":"p","v":1,"data":{"id":"p","name":"P"}}"#;
    const SPACE_GONE: &str =
        r#"{"t":"entity","scope":"spaces","kind":"space","id":"p","v":2,"gone":true}"#;
    const SYNCED: &str = r#"{"t":"synced","scope":"spaces","unread":[]}"#;
    const UNREAD: &str = r#"{"t":"synced","scope":"spaces","unread":["p"]}"#;

    fn hear(
        store: &mut Entities,
        texts: &[&str],
    ) {
        for text in texts {
            store.apply(Frame::decode(text).unwrap());
        }
    }

    fn heard(texts: &[&str]) -> Entities {
        let mut store = Entities::default();
        hear(&mut store, texts);
        store
    }

    fn resnapshot(
        before: &[&str],
        synced: &str,
    ) -> Entities {
        let mut store = heard(before);
        store.begin_snapshot();
        hear(&mut store, &[synced]);
        store
    }

    #[test]
    fn a_thread_the_daemon_deleted_is_named_once() {
        let cases = [
            ("a removal", heard(&[THREAD, GONE]), "c"),
            (
                "a tree snapshot that leaves it out",
                heard(&[THREAD, TREE_SYNCED, TREE_CLOSED, TREE_SYNCED]),
                "c",
            ),
            ("a newer version", heard(&[THREAD, NEWER]), ""),
            (
                "a removal of a thread never heard of",
                heard(&[UNKNOWN_GONE]),
                "",
            ),
            (
                "a spaces snapshot says nothing of threads",
                resnapshot(&[THREAD], SYNCED),
                "",
            ),
        ];
        for (name, mut store, expected) in cases {
            assert_eq!(store.take_departed().join(","), expected, "{name}");
            assert!(store.take_departed().is_empty(), "{name}: named once");
        }
    }

    #[test]
    fn a_space_that_goes_takes_its_threads_and_folders_with_it() {
        const FOLDER: &str = r#"{"t":"entity","scope":"space:p","kind":"folder","id":"f","v":1,"data":{"id":"f","spaceId":"p"}}"#;
        let held = [SPACE, THREAD, FOLDER, TREE_SYNCED];
        let gone = [SPACE, THREAD, FOLDER, TREE_SYNCED, SPACE_GONE];
        let cases = [
            ("a removal", heard(&gone), ("p", "c", 0)),
            (
                "a snapshot that leaves it out",
                resnapshot(&held, SYNCED),
                ("p", "c", 0),
            ),
            (
                "a snapshot that could not read it",
                resnapshot(&held, UNREAD),
                ("", "", 1),
            ),
            ("a space still listed", heard(&held), ("", "", 1)),
        ];
        for (name, mut store, (space, thread, folders)) in cases {
            let left = store.folders.values().count();
            assert_eq!(store.take_departed_spaces().join(","), space, "{name}");
            assert_eq!(store.take_departed().join(","), thread, "{name}");
            assert_eq!(left, folders, "{name}");
        }
    }
}
