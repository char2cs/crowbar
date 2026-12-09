use sidebar::{
    Changes, ChangesSource, FileAccess, FileRow, FileTreeViewSource, FilesSource, FolderPhase,
    FolderSource,
};

use crate::sidebar_view::SidebarView;
use crate::{reads, reads::files as files_reads};

impl FilesSource for SidebarView {
    fn files(&self) -> Vec<FileRow> {
        self.hub.read(|state| reads::files(state, self.follower))
    }

    fn files_stamp(&self) -> Option<u64> {
        Some(
            self.hub
                .read(|state| files_reads::panel_stamp(state, self.follower)),
        )
    }
}

impl FileTreeViewSource for SidebarView {
    fn file_tree_view(&self) -> sidebar::FileTreeView {
        crate::sidebar_view::file_tree::view_of(|key| self.settings.get(key))
    }
}

impl FolderSource for SidebarView {
    fn folder_phase(&self) -> FolderPhase {
        self.hub
            .read(|state| files_reads::phase(state, self.follower))
    }

    fn files_chat(&self) -> Option<String> {
        self.hub
            .read(|state| state.panels.chat_of(self.follower).map(str::to_owned))
    }

    fn workspace_root(&self) -> Option<String> {
        self.hub
            .read(|state| files_reads::root(state, self.follower))
    }
}

impl FileAccess for SidebarView {
    fn files_locked(&self) -> bool {
        self.hub
            .read(|state| files_reads::locked(state, self.follower))
    }

    fn files_are_local(&self) -> bool {
        self.hub
            .read(|state| files_reads::local(state, self.follower))
    }
}

impl ChangesSource for SidebarView {
    fn changes(&self) -> Changes {
        self.hub.read(|state| reads::changes(state, self.follower))
    }

    fn merge_box(&self) -> Option<sidebar::MergeBox> {
        self.hub
            .read(|state| reads::merge_box(state, self.follower))
    }

    fn changes_stamp(&self) -> Option<u64> {
        Some(
            self.hub
                .read(|state| files_reads::panel_stamp(state, self.follower)),
        )
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::live::Follower;
    use crate::live::Hub;
    use crate::live::SettingsSlot;
    use crate::live::WorkspaceRecord;
    use crate::test_support::{edit_chat, state};

    fn view_of(
        hub: &Arc<Hub>,
        follower: Follower,
    ) -> SidebarView {
        SidebarView::new(Arc::clone(hub), (SettingsSlot::default(), follower))
    }

    fn followed(chat: &str) -> (SidebarView, Arc<Hub>) {
        let (state, _) = state();
        let hub = Hub::new(state, Arc::new(|| {}));
        let view = view_of(&hub, Follower::MAIN);
        hub.edit_view(|state| state.panels.follow(Follower::MAIN, Some(chat.into())));
        (view, hub)
    }

    fn unfold_src(
        state: &mut crate::live::State,
        follower: Follower,
    ) {
        if let Some(following) = state.panels.following_mut(follower) {
            following.expansions.toggle("hw", "src");
        }
    }

    fn stamps(view: &SidebarView) -> (Option<u64>, Option<u64>) {
        (view.files_stamp(), view.changes_stamp())
    }

    fn the_stamps_stand_still_for_reads_and_move_for_every_panel_edit_the_hub_revision_misses() {
        let (view, hub) = followed("hc");
        let revision = hub.revision();
        let mut before = stamps(&view);
        assert!(before.0.is_some() && before.1.is_some());
        view.files();
        view.changes();
        assert_eq!(stamps(&view), before, "reading changes nothing");
        let edits: [fn(&mut crate::live::State); 3] = [
            |state| edit_chat(state, "hc", |panel| panel.list("", Vec::new())),
            |state| unfold_src(state, Follower::MAIN),
            |state| edit_chat(state, "hc", |panel| panel.learn_ignore("", "target/")),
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
        hub.edit(|state| state.hosts[0].store.workspaces.remove("hw"));
        let before = stamps(&view);
        let workspace: WorkspaceRecord =
            serde_json::from_value(serde_json::json!({"id": "hw", "localPath": "/w"})).unwrap();
        hub.edit(|state| state.hosts[0].store.workspaces.put("hw", 99, workspace));
        let after = stamps(&view);
        assert_ne!(after.0, before.0, "files after the workspace arrives");
        assert_ne!(after.1, before.1, "changes after the workspace arrives");
    }

    fn the_folder_follows_the_hub_from_no_workspace_to_listed() {
        let (state, _) = state();
        let hub = Hub::new(state, Arc::new(|| {}));
        let view = view_of(&hub, Follower::MAIN);
        assert_eq!(view.files().len(), 0);
        assert_eq!(view.folder_phase(), FolderPhase::NoFolder);
        assert_eq!(view.workspace_root(), None);
        assert_eq!(view.changes().files.len(), 0);
        hub.edit(|state| {
            state.panels.follow(Follower::MAIN, Some("hc".into()));
            crate::test_support::ask(state, "hc");
        });
        assert_eq!(view.files_chat().as_deref(), Some("hc"));
        assert_eq!(view.folder_phase(), FolderPhase::Loading);
        hub.edit(|state| edit_chat(state, "hc", |panel| panel.list("", Vec::new())));
        assert_eq!(view.folder_phase(), FolderPhase::Listed);
    }

    fn two_followers_of_one_chat_read_its_files_through_their_own_expansions() {
        let (mut state, _) = state();
        let window = state.panels.add();
        let hub = Hub::new(state, Arc::new(|| {}));
        let (main, pip) = (view_of(&hub, Follower::MAIN), view_of(&hub, window));
        let entries = serde_json::from_value(serde_json::json!([
            {"name": "src", "path": "src", "type": "directory"}
        ]))
        .unwrap();
        let inner = serde_json::from_value(serde_json::json!([
            {"name": "m.rs", "path": "src/m.rs", "type": "file"}
        ]))
        .unwrap();
        hub.edit_view(|state| {
            state.panels.follow(Follower::MAIN, Some("hc".into()));
            state.panels.follow(window, Some("hc".into()));
            edit_chat(state, "hc", |panel| panel.list("", entries));
            edit_chat(state, "hc", |panel| panel.list("src", inner));
            unfold_src(state, window);
        });
        assert_eq!((main.files().len(), pip.files().len()), (1, 2));
        assert_ne!(main.files_stamp(), pip.files_stamp());
        hub.edit_view(|state| state.panels.follow(window, Some("bo".into())));
        assert_eq!(main.files().len(), 1, "the main window keeps its chat");
        assert_eq!(pip.files_chat().as_deref(), Some("bo"));
    }

    const CASES: [fn(); 3] = [
        the_stamps_stand_still_for_reads_and_move_for_every_panel_edit_the_hub_revision_misses,
        the_folder_follows_the_hub_from_no_workspace_to_listed,
        two_followers_of_one_chat_read_its_files_through_their_own_expansions,
    ];

    #[test]
    fn each_panel_read_answers_for_its_follower() {
        for case in CASES {
            case();
        }
    }
}
