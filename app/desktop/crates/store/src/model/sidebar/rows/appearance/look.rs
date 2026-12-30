use sidebar::{Activity, Attention, Nesting, Titling};

use crate::model::live::Entities;
use crate::model::live::FolderRecord;
use crate::model::live::ThreadRecord;
use crate::model::sidebar::rows::forest::Tree;

pub const UNTITLED_CHAT: &str = "Untitled chat";

pub(crate) fn nesting_of(children: &[Tree]) -> Nesting {
    nesting_for(children.len())
}

fn nesting_for(children: usize) -> Nesting {
    if children == 0 {
        return Nesting::Leaf;
    }
    Nesting::Parent
}

pub(crate) fn title_of(title: &str) -> &str {
    if title.is_empty() {
        return UNTITLED_CHAT;
    }
    title
}

pub(crate) fn titling_of(title: &str) -> Titling {
    if title.is_empty() {
        return Titling::Provisional;
    }
    Titling::Final
}

pub(crate) fn activity_of(thread: Option<&ThreadRecord>) -> Activity {
    if thread.is_some_and(ThreadRecord::is_running) {
        return Activity::Working;
    }
    Activity::Idle
}

pub(crate) fn attention_of(thread: Option<&ThreadRecord>) -> Attention {
    if thread.is_some_and(|thread| thread.asking) {
        return Attention::Needed;
    }
    Attention::Unneeded
}

pub(crate) fn label_of(folder: &FolderRecord) -> String {
    folder.style.label.clone()
}

pub(crate) fn move_label(
    store: &Entities,
    thread: &ThreadRecord,
) -> Option<String> {
    let key = Some(&thread.pending_move).filter(|key| !key.is_empty())?;
    let target = store
        .folders
        .values()
        .find(|folder| folder.space_id == thread.space_id && &folder.owner_key == key);
    let label = target.map(label_of).filter(|label| !label.is_empty());
    Some(label.unwrap_or_else(|| key.clone()))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn moving(key: &str) -> Option<String> {
        let mut store = Entities::default();
        let named = serde_json::json!({"id": "f", "spaceId": "s", "ownerKey": "wt-1",
            "style": {"label": "feat"}});
        let bare = serde_json::json!({"id": "g", "spaceId": "s", "ownerKey": "wt-2"});
        for (id, row) in [("f", named), ("g", bare)] {
            store
                .folders
                .put(id, 1, serde_json::from_value(row).unwrap());
        }
        let thread = ThreadRecord {
            space_id: "s".into(),
            pending_move: key.into(),
            ..ThreadRecord::default()
        };
        move_label(&store, &thread)
    }

    #[test]
    fn a_pending_move_reads_the_label_of_the_folder_with_that_owner_key() {
        let cases = [
            ("wt-1", Some("feat")),
            ("wt-2", Some("wt-2")),
            ("wt-9", Some("wt-9")),
            ("", None),
        ];
        for (key, expected) in cases {
            assert_eq!(moving(key).as_deref(), expected, "{key}");
        }
    }

    #[test]
    fn only_a_thread_that_asks_needs_the_person() {
        let cases = [
            (r#"{"state":"running"}"#, Attention::Unneeded),
            (r#"{"state":"running","asking":true}"#, Attention::Needed),
        ];
        for (json, wanted) in cases {
            let thread = serde_json::from_str::<ThreadRecord>(json).unwrap();
            assert_eq!(attention_of(Some(&thread)), wanted, "{json}");
        }
        assert_eq!(attention_of(None), Attention::Unneeded);
    }

    #[test]
    fn titles_activity_and_nesting_read_from_the_record() {
        assert_eq!(title_of(""), UNTITLED_CHAT);
        assert_eq!(title_of("x"), "x");
        assert_eq!(titling_of(""), Titling::Provisional);
        assert_eq!(titling_of("x"), Titling::Final);
        let running = serde_json::from_str::<ThreadRecord>(r#"{"state":"running"}"#).unwrap();
        assert_eq!(activity_of(Some(&running)), Activity::Working);
        assert_eq!(activity_of(None), Activity::Idle);
        assert_eq!(nesting_for(0), Nesting::Leaf);
        assert_eq!(nesting_for(2), Nesting::Parent);
    }
}
