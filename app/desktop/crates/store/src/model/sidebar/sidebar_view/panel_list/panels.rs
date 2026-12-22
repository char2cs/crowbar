use sidebar::{FileAccess, FileRow, FileTreeViewSource, FilesSource, FolderPhase, FolderSource};

use crate::model::live::State;
use crate::model::sidebar::reads::chat::read_only;
use crate::model::sidebar::reads::{self, file::files as files_reads};
use crate::model::sidebar::sidebar_view::SidebarView;

impl FilesSource for SidebarView {
    fn files(&self) -> Vec<FileRow> {
        self.hub.read(reads::files)
    }

    fn files_stamp(&self) -> Option<u64> {
        Some(self.hub.read(files_reads::panel_stamp))
    }
}

impl FileTreeViewSource for SidebarView {
    fn file_tree_view(&self) -> sidebar::FileTreeView {
        let scope = self.hub.read(State::setting_scope);
        crate::model::sidebar::sidebar_view::file_tree::view_of(|key| {
            self.settings.get(key, &scope)
        })
    }
}

impl FolderSource for SidebarView {
    fn folder_phase(&self) -> FolderPhase {
        self.hub.read(files_reads::phase)
    }

    fn files_chat(&self) -> Option<String> {
        self.hub.read(|state| state.panels.chat.clone())
    }

    fn workspace_root(&self) -> Option<String> {
        self.hub.read(files_reads::root)
    }
}

fn followed_is_read_only(state: &State) -> bool {
    read_only::of(state, files_reads::followed_thread(state)).is_some()
}

impl FileAccess for SidebarView {
    fn files_locked(&self) -> bool {
        self.hub.read(followed_is_read_only)
    }

    fn files_are_local(&self) -> bool {
        self.hub.read(files_reads::local)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::model::live::Hub;
    use crate::model::live::SettingsSlot;
    use crate::model::live::ThreadRecord;
    use crate::test_support::state;

    fn followed(chat: &str) -> (SidebarView, Arc<Hub>) {
        let (state, _) = state();
        let hub = Hub::new(state, Arc::new(|| {}));
        let view = SidebarView::new(Arc::clone(&hub), SettingsSlot::default());
        hub.edit_view(|state| state.panels.follow(Some(chat.into())));
        (view, hub)
    }

    fn put_locked_thread(state: &mut State) {
        let folder = serde_json::json!({"id": "w", "owner": "git", "path": "/w",
            "writeDeny": {"denied": true, "reason": "locked"}});
        let thread = serde_json::json!({"thread": "in", "folderId": "w"});
        let store = &mut state.hosts[0].store;
        store
            .folders
            .put("w", 1, serde_json::from_value(folder).unwrap());
        store
            .threads
            .put("in", 1, serde_json::from_value(thread).unwrap());
    }

    fn locked_on(chat: &str) -> bool {
        let (view, hub) = followed(chat);
        hub.edit(put_locked_thread);
        view.files_locked()
    }

    fn the_files_are_locked_while_the_followed_thread_is_read_only() {
        assert_eq!(["in", "hc"].map(locked_on), [true, false]);
    }

    fn stamp(view: &SidebarView) -> Option<u64> {
        view.files_stamp()
    }

    fn the_stamp_stands_still_for_reads_and_moves_for_every_panel_edit_the_hub_revision_misses() {
        let (view, hub) = followed("hc");
        let revision = hub.revision();
        let mut before = stamp(&view);
        assert!(before.is_some());
        view.files();
        assert_eq!(stamp(&view), before, "reading changes nothing");
        let edits: [fn(&mut State); 2] = [
            |state| state.panels.list("hc", "", Vec::new()),
            |state| {
                state.panels.expansions.toggle("hc", "src");
            },
        ];
        for (nth, edit) in edits.iter().enumerate() {
            hub.edit_view(edit);
            let after = stamp(&view);
            assert_ne!(after, before, "files after edit {nth}");
            before = after;
        }
        assert_eq!(
            hub.revision(),
            revision,
            "edit_view never moves the revision"
        );
        hub.edit(|state| state.hosts[0].store.threads.remove("hc"));
        let before = stamp(&view);
        let thread = ThreadRecord {
            thread: "hc".into(),
            ..ThreadRecord::default()
        };
        hub.edit(|state| state.hosts[0].store.threads.put("hc", 99, thread));
        assert_ne!(stamp(&view), before, "files after the thread arrives");
    }

    fn the_folder_follows_the_hub_from_no_workspace_to_listed() {
        let (state, _) = state();
        let hub = Hub::new(state, Arc::new(|| {}));
        let view = SidebarView::new(Arc::clone(&hub), SettingsSlot::default());
        assert_eq!(view.files().len(), 0);
        assert_eq!(view.folder_phase(), FolderPhase::NoFolder);
        assert_eq!(view.workspace_root(), None);
        hub.edit(|state| {
            state.panels.follow(Some("hc".into()));
            state.panels.ask();
        });
        assert_eq!(view.files_chat().as_deref(), Some("hc"));
        assert_eq!(view.folder_phase(), FolderPhase::Loading);
        hub.edit(|state| state.panels.list("hc", "", Vec::new()));
        assert_eq!(view.folder_phase(), FolderPhase::Listed);
    }

    const CASES: [fn(); 3] = [
        the_files_are_locked_while_the_followed_thread_is_read_only,
        the_stamp_stands_still_for_reads_and_moves_for_every_panel_edit_the_hub_revision_misses,
        the_folder_follows_the_hub_from_no_workspace_to_listed,
    ];

    #[test]
    fn the_panels_read_what_the_followed_thread_shows() {
        for case in CASES {
            case();
        }
    }
}
