use sidebar::{Activity, Attention, Nesting, Titling};

use crate::model::live::Entities;
use crate::model::live::FolderRecord;
use crate::model::live::ThreadRecord;
use crate::model::sidebar::rows::forest::Tree;

pub const UNTITLED_CHAT: &str = "Untitled chat";
const UNKNOWN_PLACE: &str = "another folder";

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
    if !thread.is_moving() {
        return None;
    }
    let to = thread.moving_to.as_ref().map(|to| to.folder_id.as_str());
    let label = match to {
        Some("") => store
            .spaces
            .get(&thread.space_id)
            .map(|space| space.name.clone()),
        Some(folder) => store.folders.get(folder).map(label_of),
        None => folder_of_key(store, thread).map(label_of),
    };
    let named = [label, Some(thread.pending_move.clone())].into_iter();
    let known = named.flatten().find(|name| !name.is_empty());
    Some(known.unwrap_or_else(|| UNKNOWN_PLACE.to_owned()))
}

fn folder_of_key<'a>(
    store: &'a Entities,
    thread: &ThreadRecord,
) -> Option<&'a FolderRecord> {
    store.folders.values().find(|folder| {
        folder.space_id == thread.space_id && folder.owner_key == thread.pending_move
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    fn moving((key, to): (&str, Option<&str>)) -> Option<String> {
        let mut store = Entities::default();
        let named = serde_json::json!({"id": "f", "spaceId": "s", "ownerKey": "wt-1",
            "style": {"label": "feat"}});
        let bare = serde_json::json!({"id": "g", "spaceId": "s", "ownerKey": "wt-2"});
        for (id, row) in [("f", named), ("g", bare)] {
            store
                .folders
                .put(id, 1, serde_json::from_value(row).unwrap());
        }
        let space = serde_json::json!({"id": "s", "name": "Home"});
        store
            .spaces
            .put("s", 1, serde_json::from_value(space).unwrap());
        let to = to.map(|folder| serde_json::json!({"folderId": folder}));
        let thread = serde_json::json!({"spaceId": "s", "pendingMove": key, "movingTo": to});
        move_label(&store, &serde_json::from_value(thread).unwrap())
    }

    #[test]
    fn a_pending_move_reads_the_name_of_the_place_it_goes_to() {
        let cases = [
            (("wt-1", None), Some("feat")),
            (("wt-2", None), Some("wt-2")),
            (("wt-9", None), Some("wt-9")),
            (("", None), None),
            (("wt-1", Some("f")), Some("feat")),
            (("wt-2", Some("g")), Some("wt-2")),
            (("", Some("f")), Some("feat")),
            (("", Some("")), Some("Home")),
            (("", Some("gone")), Some(UNKNOWN_PLACE)),
        ];
        for (place, expected) in cases {
            assert_eq!(moving(place).as_deref(), expected, "{place:?}");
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
