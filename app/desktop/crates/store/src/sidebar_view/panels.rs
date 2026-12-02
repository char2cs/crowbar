use sidebar::{
    Changes, ChangesSource, FileAccess, FileRow, FilesSource, FolderPhase, FolderSource,
};

use crate::sidebar_view::SidebarView;
use crate::{reads, reads::files as files_reads};

impl FilesSource for SidebarView {
    fn files(&self) -> Vec<FileRow> {
        self.hub.read(reads::files)
    }

    fn workspace_root(&self) -> Option<String> {
        self.hub.read(files_reads::root)
    }

    fn file_tree_view(&self) -> sidebar::FileTreeView {
        crate::sidebar_view::file_tree::view_of(|key| self.settings.get(key))
    }

    fn files_stamp(&self) -> Option<u64> {
        Some(self.hub.read(files_reads::panel_stamp))
    }
}

impl FolderSource for SidebarView {
    fn folder_phase(&self) -> FolderPhase {
        self.hub.read(files_reads::phase)
    }

    fn files_chat(&self) -> Option<String> {
        self.hub.read(|state| state.panels.chat.clone())
    }
}

impl FileAccess for SidebarView {
    fn files_locked(&self) -> bool {
        self.hub.read(files_reads::locked)
    }

    fn files_are_local(&self) -> bool {
        self.hub.read(files_reads::local)
    }
}

impl ChangesSource for SidebarView {
    fn changes(&self) -> Changes {
        self.hub.read(reads::changes)
    }

    fn merge_box(&self) -> Option<sidebar::MergeBox> {
        self.hub.read(reads::merge_box)
    }

    fn changes_stamp(&self) -> Option<u64> {
        Some(self.hub.read(files_reads::panel_stamp))
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::live::Hub;
    use crate::live::SettingsSlot;
    use crate::live::WorkspaceRecord;
    use crate::test_support::state;

    #[test]
    fn with_no_workspace_open_the_panels_are_empty() {
        let (state, _) = state();
        let view = SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default());
        assert_eq!(view.files().len(), 0);
        assert_eq!(view.folder_phase(), FolderPhase::NoFolder);
        assert_eq!(view.workspace_root(), None);
        assert_eq!(view.changes().files.len(), 0);
    }

    fn followed(chat: &str) -> (SidebarView, Arc<Hub>) {
        let (state, _) = state();
        let hub = Hub::new(state, Arc::new(|| {}));
        let view = SidebarView::new(Arc::clone(&hub), SettingsSlot::default());
        hub.edit_view(|state| state.panels.follow(Some(chat.into())));
        (view, hub)
    }

    fn stamps(view: &SidebarView) -> (Option<u64>, Option<u64>) {
        (view.files_stamp(), view.changes_stamp())
    }

    #[test]
    fn the_stamps_stand_still_for_reads_and_move_for_every_panel_edit_the_hub_revision_misses() {
        let (view, hub) = followed("hc");
        let revision = hub.revision();
        let mut before = stamps(&view);
        assert!(before.0.is_some() && before.1.is_some());
        view.files();
        view.changes();
        assert_eq!(stamps(&view), before, "reading changes nothing");
        let edits: [fn(&mut crate::live::State); 3] = [
            |state| state.panels.list("hc", "", Vec::new()),
            |state| {
                state.panels.expansions.toggle("hw", "src");
            },
            |state| state.panels.learn_ignore("hc", "", "target/"),
        ];
        for (nth, edit) in edits.iter().enumerate() {
            hub.edit_view(edit);
            let after = stamps(&view);
            assert_ne!(after.0, before.0, "files after edit {nth}");
            assert_ne!(after.1, before.1, "changes after edit {nth}");
            before = after;
        }
        assert_eq!(
            hub.revision(),
            revision,
            "edit_view never moves the revision"
        );
    }

    #[test]
    fn the_stamps_move_when_the_followed_chats_workspace_arrives_without_a_panel_edit() {
        let (mut state, _) = state();
        state.hosts[0].store.workspaces.remove("hw");
        let hub = Hub::new(state, Arc::new(|| {}));
        let view = SidebarView::new(Arc::clone(&hub), SettingsSlot::default());
        hub.edit_view(|state| state.panels.follow(Some("hc".into())));
        let before = stamps(&view);
        let workspace: WorkspaceRecord =
            serde_json::from_value(serde_json::json!({"id": "hw", "localPath": "/w"})).unwrap();
        hub.edit(|state| state.hosts[0].store.workspaces.put("hw", 99, workspace));
        let after = stamps(&view);
        assert_ne!(after.0, before.0);
        assert_ne!(after.1, before.1);
    }

    #[test]
    fn the_folder_loads_from_its_ask_until_its_root_is_listed() {
        let (mut state, _) = state();
        state.panels.follow(Some("hc".into()));
        state.panels.ask();
        let hub = Hub::new(state, Arc::new(|| {}));
        let view = SidebarView::new(Arc::clone(&hub), SettingsSlot::default());
        assert_eq!(view.files_chat().as_deref(), Some("hc"));
        assert_eq!(view.folder_phase(), FolderPhase::Loading);
        hub.edit(|state| state.panels.list("hc", "", Vec::new()));
        assert_eq!(view.folder_phase(), FolderPhase::Listed);
    }
}
