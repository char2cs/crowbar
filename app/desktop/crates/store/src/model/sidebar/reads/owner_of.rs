use crate::model::live::thread_folder::owned_folder;
use crate::model::live::{DraftThread, Entities, FolderRecord, HostSlot, State};
use crate::model::sidebar::rows::appearance::decor::Decor;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct OwnerOf {
    pub space: String,
    pub folder: String,
    pub extension: String,
}

impl OwnerOf {
    pub(crate) fn new(
        space: &str,
        (folder, extension): (&str, &str),
    ) -> Self {
        Self {
            space: space.to_owned(),
            folder: folder.to_owned(),
            extension: extension.to_owned(),
        }
    }
}

const MAX_DEPTH: usize = 64;
const USER_OWNER: &str = "user";

pub(crate) fn of_thread(
    state: &State,
    chat: &str,
) -> Option<OwnerOf> {
    state.hosts.iter().find_map(|slot| in_slot(slot, chat))
}

fn in_slot(
    slot: &HostSlot,
    chat: &str,
) -> Option<OwnerOf> {
    let thread = slot.store.threads.get(chat)?;
    let owned = owned_folder(&slot.store, chat)?;
    Some(OwnerOf::new(&thread.space_id, (&owned.id, &owned.owner)))
}

pub(crate) fn outside_gone_folder(
    state: &State,
    draft: &DraftThread,
) -> Option<DraftThread> {
    let slot = crate::model::sidebar::reads::project::selection::host_of(state, &draft.space)?;
    let listed = slot.store.tree_landed(&draft.space);
    let shown = state.intents.view(slot);
    let held = shown.folders.get(&draft.folder).is_some();
    let gone = listed && !held && !draft.folder.is_empty();
    gone.then(|| DraftThread {
        folder: String::new(),
        parent: String::new(),
        ..draft.clone()
    })
}

pub(crate) fn settled(
    state: &State,
    draft: DraftThread,
) -> DraftThread {
    let draft = outside_gone_folder(state, &draft).unwrap_or(draft);
    let Some(slot) = crate::model::sidebar::reads::project::selection::host_of(state, &draft.space)
    else {
        return draft;
    };
    let decor = Decor::of(slot, &draft.space, &state.icons);
    if !owner_is_off(slot, &|owner| decor.is_off(owner), &draft.folder) {
        return draft;
    }
    DraftThread {
        folder: String::new(),
        parent: String::new(),
        ..draft
    }
}

fn owner_is_off(
    slot: &HostSlot,
    is_off: &dyn Fn(&str) -> bool,
    folder: &str,
) -> bool {
    nearest(&slot.store, folder).is_some_and(|owned| is_off(&owned.owner))
}

pub(crate) fn is_owned(folder: &FolderRecord) -> bool {
    !folder.owner.is_empty() && folder.owner != USER_OWNER
}

pub(crate) fn nearest<'a>(
    store: &'a Entities,
    folder: &str,
) -> Option<&'a FolderRecord> {
    let first = store.folders.get(folder);
    let above = std::iter::successors(first, |at| store.folders.get(&at.parent_id));
    above.take(MAX_DEPTH).find(|at| is_owned(at))
}

pub(crate) fn folder_of<'a>(
    store: &'a Entities,
    row: &str,
) -> Option<&'a FolderRecord> {
    store.folders.get(row).or_else(|| {
        store
            .folders
            .values()
            .find(|folder| !folder.detached && folder.for_thread == row)
    })
}

pub(crate) fn lacks_checkout(
    store: &Entities,
    row: &str,
) -> bool {
    let thread = store.threads.get(row);
    let folder = thread.map_or(row, |thread| thread.folder_id.as_str());
    nearest(store, folder).is_some_and(|owned| {
        let is_branch = !owned.parent_id.is_empty();
        is_branch && is_without_checkout(owned)
    })
}

pub(crate) fn is_without_checkout(folder: &FolderRecord) -> bool {
    let stands_for_a_thread = !folder.for_thread.is_empty();
    stands_for_a_thread && folder.path.is_empty()
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use daemonapi::Frame;

    use super::*;
    use crate::footer::Mode;
    use crate::model::live::Intent;
    use crate::test_support::state;

    fn folders(state: &mut State) {
        let store = &mut state.hosts[0].store;
        let rows = [
            json!({"id": "w", "owner": "ext"}),
            json!({"id": "u", "parentId": "w"}),
            json!({"id": "mine", "owner": "user"}),
            json!({"id": "plain"}),
        ];
        for row in rows {
            let id = row["id"].as_str().unwrap().to_owned();
            store
                .folders
                .put(&id, 1, serde_json::from_value(row).unwrap());
        }
        for (chat, at) in [
            ("a", "w"),
            ("b", "u"),
            ("c", "mine"),
            ("d", "plain"),
            ("e", ""),
        ] {
            let row = json!({"thread": chat, "spaceId": "p", "folderId": at});
            store
                .threads
                .put(chat, 1, serde_json::from_value(row).unwrap());
        }
    }

    fn tree_synced(scope: &str) -> Frame {
        Frame::Synced {
            scope: scope.into(),
            unread: Vec::new(),
        }
    }

    fn draft_at(folder: &str) -> DraftThread {
        DraftThread {
            id: "draft-1".into(),
            space: "p".into(),
            folder: folder.into(),
            parent: "t".into(),
            mode: Mode::New,
        }
    }

    #[test]
    fn a_thread_reads_the_nearest_owned_folder_at_or_above_it() {
        let (mut state, _) = state();
        folders(&mut state);
        let owned = Some(OwnerOf::new("p", ("w", "ext")));
        let cases = [
            ("on the owned folder", "a", owned.clone()),
            ("in a user folder inside it", "b", owned.clone()),
            ("in a folder the user owns", "c", None),
            ("in an unowned folder", "d", None),
            ("at the space level", "e", None),
            ("an unknown thread", "nope", None),
        ];
        for (name, chat, expected) in cases {
            assert_eq!(of_thread(&state, chat), expected, "{name}");
        }
    }

    #[test]
    fn an_owner_that_is_off_is_found_from_its_folder_and_the_folders_inside_it() {
        let (mut state, _) = state();
        folders(&mut state);
        let slot = &state.hosts[0];
        let cases = [
            ("owner off", "ext", "w", true),
            ("folder inside it", "ext", "u", true),
            ("owner on", "other", "w", false),
            ("a user folder", "ext", "plain", false),
            ("the space level", "ext", "", false),
            ("an unknown folder", "ext", "gone", false),
        ];
        for (name, off, folder, expected) in cases {
            let is_off = |owner: &str| owner == off;
            assert_eq!(owner_is_off(slot, &is_off, folder), expected, "{name}");
        }
    }

    #[test]
    fn only_a_row_standing_for_a_thread_without_a_directory_lacks_its_checkout() {
        let (mut state, _) = state();
        let store = &mut state.hosts[0].store;
        let rows = [
            json!({"id": "branch", "parentId": "repo", "owner": "git", "forThread": "t"}),
            json!({"id": "out", "parentId": "repo", "owner": "git", "forThread": "t", "path": "/w"}),
            json!({"id": "plain", "parentId": "repo", "owner": "dw"}),
            json!({"id": "repo", "owner": "git", "forThread": "t"}),
            json!({"id": "under", "parentId": "branch"}),
        ];
        for row in rows {
            let id = row["id"].as_str().unwrap().to_owned();
            store
                .folders
                .put(&id, 1, serde_json::from_value(row).unwrap());
        }
        let cases = [
            ("branch", true),
            ("under", true),
            ("out", false),
            ("plain", false),
            ("repo", false),
        ];
        for (row, lacking) in cases {
            assert_eq!(lacks_checkout(store, row), lacking, "{row}");
        }
    }

    #[test]
    fn a_draft_in_a_folder_still_being_made_stays_there() {
        let (mut state, _) = state();
        state.apply("local", tree_synced("space:p"));
        assert!(
            outside_gone_folder(&state, &draft_at("n")).is_some(),
            "gone"
        );
        let made = Intent::FolderMade {
            space: "p".into(),
            folder: "n".into(),
            parent: String::new(),
            name: "New".into(),
        };
        let store = state.hosts[0].store.clone();
        state.intents.hold(("local", made), &store);
        assert_eq!(outside_gone_folder(&state, &draft_at("n")), None);
    }

    #[test]
    fn settling_a_draft_in_an_unknown_space_leaves_it_alone() {
        let (state, _) = state();
        let lost = DraftThread {
            space: "gone".into(),
            ..draft_at("w")
        };
        assert_eq!(settled(&state, lost.clone()), lost);
    }
}
