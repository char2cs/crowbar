use crate::model::live::held::{Entities, FolderStateKind, ThreadState};
use crate::model::live::state::lookup::thread_folder::owned_folder;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum FolderSetup {
    SettingUp,
    Failed,
    There,
}

pub(crate) fn of(
    store: &Entities,
    thread: &str,
) -> FolderSetup {
    let said = store.threads.get(thread).and_then(|held| held.state);
    let folder = owned_folder(store, thread).map(|folder| folder.state.kind);
    match (said, folder) {
        (Some(ThreadState::Failed), Some(FolderStateKind::Busy | FolderStateKind::Failed)) => {
            FolderSetup::Failed
        },
        (Some(ThreadState::Pending), _) | (_, Some(FolderStateKind::Busy)) => {
            FolderSetup::SettingUp
        },
        _ => FolderSetup::There,
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::test_support::state;

    type Case = (Option<ThreadState>, &'static str, FolderSetup);

    const CASES: [Case; 8] = [
        (Some(ThreadState::Failed), "ready", FolderSetup::There),
        (Some(ThreadState::Failed), "failed", FolderSetup::Failed),
        (None, "ready", FolderSetup::There),
        (Some(ThreadState::Ready), "failed", FolderSetup::There),
        (Some(ThreadState::Running), "ready", FolderSetup::There),
        (Some(ThreadState::Pending), "ready", FolderSetup::SettingUp),
        (Some(ThreadState::Ready), "busy", FolderSetup::SettingUp),
        (Some(ThreadState::Failed), "busy", FolderSetup::Failed),
    ];

    #[test]
    fn a_folder_is_there_once_the_thread_and_its_folder_are_set_up() {
        for (said, kind, expected) in CASES {
            let (mut state, _) = state();
            let store = &mut state.hosts[0].store;
            store.threads.alter("hc", |thread| thread.state = said);
            let folder = json!({"id": "w", "forThread": "hc", "state": {"kind": kind}});
            let folder = serde_json::from_value(folder).unwrap();
            store.folders.put("w", 99, folder);
            assert_eq!(of(store, "hc"), expected, "{said:?} {kind}");
        }
    }
}
