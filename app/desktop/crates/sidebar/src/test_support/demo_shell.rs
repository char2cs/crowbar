use slotview::SpaceAction;
use std::cell::RefCell;

use crate::error::Error;
use crate::session::{
    Activity, AvatarTint, Command, FileRow, Focus, FolderIcon, HostId, HostState, IconSource,
    IconTarget, Mark, Nesting, PanelContext, PanelEntry, ProjectId, Row, RowId, RowKind, ScopeSync,
    Sink, Titling,
};

pub(super) const MAIN: &str = "main";
const RICH_COUNTS: (usize, usize) = (3, 2);
const GIT_SPACE_ACTIONS: &str = r#"[
    {"id":"git.add-repo","placement":"menu","on":"always","label":"Import a Repo…",
     "order":"before:new-folder",
     "input":{"directory":{"title":"Add repository","submit":"Add repository"}}}
]"#;

#[derive(Debug)]
pub struct DemoShell {
    pub(super) rows: RefCell<Vec<Row>>,
    pub(super) active: RefCell<ProjectId>,
    pub(super) spaces: usize,
    pub(super) hosts: usize,
    pub(super) shown: HostId,
    pub(super) remote: HostState,
    pub(super) sync: ScopeSync,
    pub(super) focus: Focus,
    pub(super) refused: Vec<Command>,
    pub(super) removable: Vec<String>,
    pub(super) busy_icons: Vec<IconTarget>,
    pub(super) adding: Vec<String>,
    pub(super) space_actions: Vec<SpaceAction>,
    pub(super) folder_icon: Option<FolderIcon>,
    pub(super) files: Option<Vec<FileRow>>,
    pub(super) panels: Vec<PanelEntry>,
    pub(super) panel_context: PanelContext,
    pub(super) review_waits: bool,
}

impl DemoShell {
    pub fn reference() -> Self {
        Self::with_rows(reference_rows(), (2, 1))
    }

    pub fn rich() -> Self {
        Self::with_rows(rich_rows(), RICH_COUNTS)
    }

    pub fn awaiting_review() -> Self {
        Self {
            review_waits: true,
            ..Self::reference()
        }
    }

    pub fn alone() -> Self {
        Self {
            spaces: 1,
            ..Self::rich()
        }
    }

    pub fn empty() -> Self {
        Self::with_rows(Vec::new(), (0, 1))
    }

    pub fn loading() -> Self {
        Self {
            sync: ScopeSync::Pending,
            ..Self::reference()
        }
    }

    pub fn showing_down_host() -> Self {
        Self {
            spaces: 0,
            sync: ScopeSync::Pending,
            ..Self::on_down_host()
        }
    }

    pub fn on_down_host() -> Self {
        Self {
            shown: HostId::from("devbox"),
            ..Self::rich()
        }
    }

    pub fn on_empty_host() -> Self {
        Self {
            spaces: 0,
            ..Self::on_down_host()
        }
    }

    pub fn on_unpaired_host() -> Self {
        Self {
            remote: HostState::NeedsRepair,
            ..Self::on_down_host()
        }
    }

    fn with_rows(
        rows: Vec<Row>,
        (spaces, hosts): (usize, usize),
    ) -> Self {
        Self {
            rows: RefCell::new(rows),
            active: RefCell::new(ProjectId::from("inv")),
            spaces,
            hosts,
            shown: HostId::from("local"),
            remote: HostState::Down,
            sync: ScopeSync::Ready,
            focus: Focus::Workspace,
            refused: Vec::new(),
            removable: Vec::new(),
            busy_icons: Vec::new(),
            adding: Vec::new(),
            space_actions: Vec::new(),
            folder_icon: None,
            files: None,
            panels: Vec::new(),
            panel_context: PanelContext::default(),
            review_waits: false,
        }
    }

    #[must_use]
    pub fn with_panels(
        mut self,
        panels: Vec<PanelEntry>,
    ) -> Self {
        self.panels = panels;
        self
    }

    #[must_use]
    pub fn with_panel_context(
        mut self,
        context: PanelContext,
    ) -> Self {
        self.panel_context = context;
        self
    }

    #[must_use]
    pub fn with_focus(
        mut self,
        focus: Focus,
    ) -> Self {
        self.focus = focus;
        self
    }

    #[must_use]
    pub fn with_remote(
        mut self,
        state: HostState,
    ) -> Self {
        self.remote = state;
        self
    }

    #[must_use]
    pub fn refusing(
        mut self,
        command: Command,
    ) -> Self {
        self.refused.push(command);
        self
    }

    #[must_use]
    pub fn with_removable_folder(
        mut self,
        path: &str,
    ) -> Self {
        self.removable.push(path.to_owned());
        self
    }

    #[must_use]
    pub fn with_busy_icon(
        mut self,
        target: IconTarget,
    ) -> Self {
        self.busy_icons.push(target);
        self
    }

    #[must_use]
    pub fn with_files(
        mut self,
        files: Vec<FileRow>,
    ) -> Self {
        self.files = Some(files);
        self
    }

    #[must_use]
    pub fn with_git_space_actions(mut self) -> Self {
        self.space_actions = SpaceAction::read_all(GIT_SPACE_ACTIONS)
            .unwrap_or_default()
            .into_iter()
            .map(|item| item.of_extension("git", "Git"))
            .collect();
        self
    }

    #[must_use]
    pub fn with_space_actions(
        mut self,
        actions: Vec<SpaceAction>,
    ) -> Self {
        self.space_actions = actions;
        self
    }

    #[must_use]
    pub fn with_git_owned_folder(mut self) -> Self {
        if let Some(repo) = self.rows.get_mut().first_mut() {
            repo.owner = Some("git".to_owned());
        }
        self.folder_icon = Some(FolderIcon {
            extension: "git".to_owned(),
            action: "git.change-icon".to_owned(),
            sources: vec![IconSource {
                id: "forge".to_owned(),
                label: "GitHub".to_owned(),
                icon: "star".to_owned(),
            }],
        });
        self
    }

    #[must_use]
    pub fn with_adding(
        mut self,
        folder: &str,
    ) -> Self {
        self.adding.push(folder.to_owned());
        self
    }

    fn rename(
        &self,
        row: &RowId,
        name: &str,
    ) -> Result<(), Error> {
        let mut rows = self.rows.borrow_mut();
        let taken = rows
            .iter()
            .any(|other| &other.id != row && other.label == name);
        if taken {
            return Err(already_exists(name));
        }
        for found in rows.iter_mut().filter(|other| &other.id == row) {
            name.clone_into(&mut found.label);
            found.titling = Titling::Final;
        }
        Ok(())
    }
}

fn already_exists(name: &str) -> Error {
    Error::Refused {
        reason: format!("\"{name}\" already exists"),
    }
}

impl Sink for DemoShell {
    fn dispatch(
        &self,
        command: Command,
    ) -> Result<(), Error> {
        match command {
            Command::SelectProject(project) => *self.active.borrow_mut() = project,
            Command::Rename { row, name } => return self.rename(&row, &name),
            Command::CommitRemoval(row) => {
                self.rows.borrow_mut().retain(|other| other.id != row);
            },
            _ => {},
        }
        Ok(())
    }
}
fn demo_folder(
    id: &str,
    label: &str,
    letter: char,
    tint: AvatarTint,
) -> Row {
    let mut row = Row::new(id, RowKind::Folder, 0, label);
    row.mark = Some(Mark::Letter { letter, tint });
    row.nesting = Nesting::Parent;
    row
}

fn reference_rows() -> Vec<Row> {
    let main = Row::new(MAIN, RowKind::Chat, 1, MAIN);
    let mut chat = Row::new("chat", RowKind::Chat, 1, "Untitled chat");
    chat.titling = Titling::Provisional;
    vec![
        demo_folder("demo", "demo", 'D', AvatarTint::Slate),
        main,
        chat,
    ]
}

fn rich_rows() -> Vec<Row> {
    let mut rows = reference_rows();
    let mut working = Row::new("working", RowKind::Chat, 1, "Refactor the sync loop");
    working.activity = Activity::Working;
    let mut folder = Row::new("folder", RowKind::Folder, 1, "Experiments");
    folder.nesting = Nesting::Parent;
    let child = Row::new("child", RowKind::Chat, 2, "spike");
    rows.extend([working, folder, child]);
    rows
}
