use slotview::{Badge, SpaceAction, Tone};

use super::DemoShell;
use crate::session::{
    ActiveSpace, AvatarTint, Command, CurrentChat, Expansion, ExtensionPanels, FileAccess,
    FileKind, FileRow, FileTreeViewSource, FilesSource, Focus, FolderIcon, FolderIcons,
    FolderPhase, FolderSource, Host, HostChoice, HostId, HostKind, HostSpaces, HostState,
    IconTarget, Mark, MoveTarget, PaneFocus, PanelContext, PanelEntry, Project, ProjectId,
    ProjectTree, Requests, ReviewWait, RowActions, RowId, ScopeSync, SpaceActions, SpaceList,
};

impl HostSpaces for DemoShell {
    fn sync_on(
        &self,
        _: &HostId,
    ) -> ScopeSync {
        self.sync
    }

    fn projects_on(
        &self,
        host: &HostId,
    ) -> Vec<Project> {
        if host != &self.shown {
            return Vec::new();
        }
        self.projects()
    }
}

impl SpaceList for DemoShell {
    fn projects(&self) -> Vec<Project> {
        let names = [
            ("inv", Mark::Fallback),
            ("website", Mark::Fallback),
            (
                "api",
                Mark::Letter {
                    letter: 'A',
                    tint: AvatarTint::Emerald,
                },
            ),
        ];
        names
            .into_iter()
            .take(self.spaces)
            .map(|(name, mark)| Project {
                id: ProjectId::from(name),
                name: name.to_owned(),
                mark,
                host: self.shown.clone(),
            })
            .collect()
    }
}

impl HostChoice for DemoShell {
    fn hosts(&self) -> Vec<Host> {
        let local = Host {
            id: HostId::from("local"),
            name: "This computer".into(),
            kind: HostKind::Local,
            state: HostState::Up,
            endpoint: None,
        };
        if self.hosts < 2 {
            return vec![local];
        }
        let remote = Host {
            id: HostId::from("devbox"),
            name: "devbox".into(),
            kind: HostKind::Remote,
            state: self.remote,
            endpoint: Some("devbox.internal:7421".into()),
        };
        vec![local, remote]
    }

    fn shown_host(&self) -> Option<HostId> {
        Some(self.shown.clone())
    }
}

impl ReviewWait for DemoShell {
    fn awaits_review(&self) -> bool {
        self.review_waits
    }
}

impl ActiveSpace for DemoShell {
    fn active_project(&self) -> Option<ProjectId> {
        Some(self.active.borrow().clone())
    }

    fn tree(
        &self,
        project: &ProjectId,
    ) -> ProjectTree {
        let mut tree = ProjectTree {
            sync: self.sync,
            ..ProjectTree::default()
        };
        if project == &*self.active.borrow() {
            tree.rows.clone_from(&self.rows.borrow());
        }
        tree
    }
}

impl CurrentChat for DemoShell {}

impl ExtensionPanels for DemoShell {
    fn extension_panels(&self) -> Vec<PanelEntry> {
        self.panels.clone()
    }

    fn panel_context(&self) -> PanelContext {
        self.panel_context.clone()
    }
}

impl PaneFocus for DemoShell {
    fn focus(&self) -> Focus {
        self.focus
    }

    fn can_start_terminal_thread(&self) -> bool {
        true
    }
}

impl RowActions for DemoShell {
    fn move_targets(
        &self,
        _row: &RowId,
    ) -> Vec<MoveTarget> {
        Vec::new()
    }

    fn serves(
        &self,
        command: &Command,
    ) -> bool {
        !self.refused.contains(command)
    }

    fn can_remove_folder(
        &self,
        path: &str,
    ) -> bool {
        self.removable.iter().any(|folder| folder == path)
    }
}

impl FolderIcons for DemoShell {
    fn folder_icon(
        &self,
        _project: &ProjectId,
        owner: &str,
    ) -> Option<FolderIcon> {
        self.folder_icon
            .clone()
            .filter(|icon| icon.extension == owner)
    }
}

impl SpaceActions for DemoShell {
    fn space_actions(
        &self,
        _project: &ProjectId,
    ) -> Vec<SpaceAction> {
        self.space_actions.clone()
    }
}

impl FilesSource for DemoShell {
    fn files(&self) -> Vec<FileRow> {
        if let Some(files) = &self.files {
            return files.clone();
        }
        let file = |path: &str, name: &str, depth, kind, badges| FileRow {
            path: path.to_owned(),
            name: name.to_owned(),
            depth,
            kind,
            badges,
        };
        vec![
            file(
                "src",
                "src",
                0,
                FileKind::Directory(Expansion::Expanded),
                Vec::new(),
            ),
            file(
                "src/main.rs",
                "main.rs",
                1,
                FileKind::File,
                letter("M", Tone::Warning),
            ),
            file(
                "src/lib.rs",
                "lib.rs",
                1,
                FileKind::File,
                letter("A", Tone::Positive),
            ),
            file("README.md", "README.md", 0, FileKind::File, Vec::new()),
        ]
    }
}

impl FileTreeViewSource for DemoShell {}

fn letter(
    text: &str,
    tone: Tone,
) -> Vec<Badge> {
    vec![Badge {
        icon: None,
        text: Some(text.to_owned()),
        tone,
        tooltip: None,
        lead: false,
        compact: false,
    }]
}

impl FileAccess for DemoShell {}

impl FolderSource for DemoShell {
    fn folder_phase(&self) -> FolderPhase {
        FolderPhase::Listed
    }

    fn files_chat(&self) -> Option<String> {
        None
    }

    fn workspace_root(&self) -> Option<String> {
        Some("/work/demo".to_owned())
    }
}

impl Requests for DemoShell {
    fn icon_busy(
        &self,
        target: &IconTarget,
    ) -> bool {
        self.busy_icons.contains(target)
    }

    fn adding(
        &self,
        folder: &str,
    ) -> bool {
        self.adding.iter().any(|adding| adding == folder)
    }
}
