use std::cell::{Cell, RefCell};
use std::collections::BTreeMap;
use std::sync::Arc;

use gradient::{Point, SpaceTheme};
use keymap::Keymap;
use settings::LookChoice;
use sidebar::{
    ActiveSpace, Command, CurrentChat, DemoShell, Error, Focus, Host, HostChoice, HostId,
    HostSpaces, HostState, MoveTarget, PaneFocus, Project, ProjectId, ProjectTree, RowActions,
    RowId, ScopeSync, SearchSource, SearchSpace, Sink, SpaceActions, SpaceList,
};
use slotview::{Action, SpaceAction};
use store::FolderListing;
use store::extensions::{ModalOpening, RowOpening};
use threadview::{Extensions, Folders};
use tokio::runtime::{Handle, Runtime};
use transport::{HostRegistry, MemoryTokenStore, Transport};

use crate::phone::link::error::Result;
use crate::phone::shown::ports::hosts::Hosts;

pub(crate) const BOARD: &str = "board";
const ACTIONS: &str =
    r#"[{"id":"git.discard","placement":"menu","on":"always","label":"Discard…"}]"#;

pub(crate) struct Desk {
    demo: DemoShell,
    pub(crate) shown: RefCell<Option<HostId>>,
    pub(crate) read: RefCell<Option<String>>,
    pub(crate) paired: Cell<usize>,
    pub(crate) asked: RefCell<Vec<Command>>,
    pub(crate) left: Cell<usize>,
    pub(crate) woken: Cell<usize>,
    pub(crate) browsed: RefCell<Vec<String>>,
    pub(crate) mode: Cell<Option<&'static str>>,
    pub(crate) themes: RefCell<BTreeMap<String, String>>,
    pub(crate) refuses: Cell<bool>,
    pub(crate) chord: Cell<Option<&'static str>>,
    pub(crate) state: Cell<Option<HostState>>,
    pub(crate) viewed: Cell<Option<&'static str>>,
    pub(crate) adopted: RefCell<Vec<(String, String)>>,
    pub(crate) dialog: RefCell<Option<ModalOpening>>,
    pub(crate) gone: RefCell<Option<String>>,
    pub(crate) name: Cell<Option<&'static str>>,
    pub(crate) unused: Cell<Option<&'static str>>,
    transport: Arc<Transport>,
    runtime: Runtime,
}

impl Desk {
    pub(crate) fn of(demo: DemoShell) -> Self {
        let tokens = Arc::new(MemoryTokenStore::default());
        let transport = Transport::remote_only(Arc::new(HostRegistry::in_memory()), tokens);
        let runtime = tokio::runtime::Builder::new_current_thread().build();
        Self {
            shown: RefCell::new(demo.shown_host()),
            paired: Cell::new(usize::MAX),
            read: RefCell::default(),
            asked: RefCell::default(),
            left: Cell::default(),
            woken: Cell::default(),
            browsed: RefCell::default(),
            mode: Cell::default(),
            themes: RefCell::new(BTreeMap::from([("website".to_owned(), coloured())])),
            refuses: Cell::default(),
            chord: Cell::default(),
            state: Cell::default(),
            viewed: Cell::default(),
            adopted: RefCell::default(),
            dialog: RefCell::default(),
            unused: Cell::default(),
            gone: RefCell::default(),
            name: Cell::default(),
            transport: Arc::new(transport),
            runtime: runtime.expect("a runtime"),
            demo,
        }
    }
}

impl Desk {
    fn take_theme(
        &self,
        space: &str,
        theme: String,
    ) -> std::result::Result<(), Error> {
        if self.refuses.get() {
            let reason = "the computer is busy".to_owned();
            return Err(Error::Refused { reason });
        }
        self.themes.borrow_mut().insert(space.to_owned(), theme);
        Ok(())
    }

    fn marked(
        &self,
        mut tree: ProjectTree,
    ) -> ProjectTree {
        let viewed = self.viewed.get();
        let rows = tree.rows.iter_mut();
        for row in rows.filter(|row| Some(row.id.as_str()) == viewed) {
            row.view = Some(BOARD.to_owned());
        }
        if self.dialog.borrow().is_some() {
            let rows = tree.rows.iter_mut();
            rows.for_each(|row| row.actions = offered());
        }
        tree
    }
}

pub(crate) fn coloured() -> String {
    let mut theme = SpaceTheme::default();
    theme.field_mut().place(Point::at_share([0.2, 0.2]));
    store::theme_text(&theme).expect("a text")
}

fn offered() -> Vec<Action> {
    let actions = Action::read_all(ACTIONS).expect("a menu");
    let actions = actions.into_iter();
    actions
        .map(|action| action.of_extension("git", "Git"))
        .collect()
}

impl HostChoice for Desk {
    fn hosts(&self) -> Vec<Host> {
        let hosts = self.demo.hosts().into_iter().map(|host| Host {
            state: self.state.get().unwrap_or(host.state),
            ..host
        });
        hosts.take(self.paired.get()).collect()
    }

    fn shown_host(&self) -> Option<HostId> {
        self.shown.borrow().clone()
    }
}

impl HostSpaces for Desk {
    fn sync_on(
        &self,
        host: &HostId,
    ) -> ScopeSync {
        if self.demo.shown_host().as_ref() == Some(host) {
            return self.demo.sync_on(host);
        }
        ScopeSync::Pending
    }

    fn projects_on(
        &self,
        host: &HostId,
    ) -> Vec<Project> {
        let mut spaces = self.demo.projects_on(host);
        for (space, name) in spaces.iter_mut().zip(self.name.get()) {
            name.clone_into(&mut space.name);
        }
        spaces
    }
}

impl SpaceList for Desk {
    fn projects(&self) -> Vec<Project> {
        let shown = self.shown_host();
        shown.map_or_default(|shown| self.projects_on(&shown))
    }
}

impl CurrentChat for Desk {
    fn current_chat(&self) -> Option<RowId> {
        self.read.borrow().as_deref().map(RowId::from)
    }
}

impl PaneFocus for Desk {
    fn focus(&self) -> Focus {
        self.demo.focus()
    }

    fn can_start_terminal_thread(&self) -> bool {
        self.demo.can_start_terminal_thread()
    }
}

impl RowActions for Desk {
    fn move_targets(
        &self,
        row: &RowId,
    ) -> Vec<MoveTarget> {
        self.demo.move_targets(row)
    }

    fn serves(
        &self,
        command: &Command,
    ) -> bool {
        self.demo.serves(command)
    }

    fn can_remove_folder(
        &self,
        path: &str,
    ) -> bool {
        self.demo.can_remove_folder(path)
    }
}

impl SpaceActions for Desk {
    fn space_actions(
        &self,
        project: &ProjectId,
    ) -> Vec<SpaceAction> {
        self.demo.space_actions(project)
    }
}

impl SearchSource for Desk {
    fn search_spaces(&self) -> Vec<SearchSpace> {
        self.demo.search_spaces()
    }
}

impl Extensions for Desk {
    fn row_opening(
        &self,
        _: (&RowId, &str, &str),
    ) -> std::result::Result<RowOpening, Error> {
        let dialog = self.dialog.borrow().clone();
        let opening = dialog.map(|dialog| RowOpening::Modal(Box::new(dialog)));
        Ok(opening.unwrap_or(RowOpening::Call))
    }

    fn dialog_gone(
        &self,
        _: (&str, &str),
    ) -> Option<String> {
        self.gone.borrow().clone()
    }
}

impl Folders for Desk {
    fn listing(
        &self,
        _: &HostId,
        _: &str,
    ) -> Option<FolderListing> {
        None
    }

    fn ask(
        &self,
        _: &HostId,
        path: &str,
    ) {
        self.browsed.borrow_mut().push(path.to_owned());
    }
}

impl ActiveSpace for Desk {
    fn active_project(&self) -> Option<ProjectId> {
        let listed = self.projects();
        let active = self.demo.active_project();
        active.filter(|active| listed.iter().any(|project| &project.id == active))
    }

    fn tree(
        &self,
        project: &ProjectId,
    ) -> ProjectTree {
        let is_shown = self.shown_host() == self.demo.shown_host();
        let is_known = self.projects().iter().any(|space| &space.id == project);
        if is_shown && is_known {
            return self.marked(self.demo.tree(project));
        }
        ProjectTree::default()
    }

    fn has_no_turn(
        &self,
        thread: &RowId,
    ) -> Option<bool> {
        let unused = self.unused.get()?;
        Some(thread.as_str() == unused)
    }

    fn space_theme(
        &self,
        project: &ProjectId,
    ) -> Option<String> {
        self.themes.borrow().get(project.as_str()).cloned()
    }
}

impl Sink for Desk {
    fn dispatch(
        &self,
        command: Command,
    ) -> std::result::Result<(), Error> {
        self.asked.borrow_mut().push(command.clone());
        if let Command::SelectHost(host) = &command {
            self.shown.replace(Some(host.clone()));
        }
        if let Command::SetSpaceTheme { project, theme } = command {
            return self.take_theme(project.as_str(), theme);
        }
        self.demo.dispatch(command)
    }
}

impl Hosts for Desk {
    fn read(
        &self,
        thread: Option<&str>,
    ) {
        self.read.replace(thread.map(str::to_owned));
    }

    fn look(&self) -> LookChoice {
        LookChoice {
            mode: self.mode.get().map(str::to_owned),
            ..LookChoice::default()
        }
    }

    fn keymap(&self) -> Keymap {
        let own = self.chord.get().map(|chord| ("agent.newChat", chord));
        Keymap::with_overrides(own)
    }

    fn line(&self) -> (Arc<Transport>, Handle) {
        (Arc::clone(&self.transport), self.runtime.handle().clone())
    }

    fn adopt(
        &self,
        host: &protocol::HostId,
        client: &str,
    ) -> Result<()> {
        let adopted = (host.as_str().to_owned(), client.to_owned());
        self.adopted.borrow_mut().push(adopted);
        self.paired.set(usize::MAX);
        Ok(())
    }

    fn deliver_settings(&self) {}

    fn leave(&self) {
        self.left.update(|left| left + 1);
    }

    fn come_back(&self) {
        self.woken.update(|woken| woken + 1);
    }
}
