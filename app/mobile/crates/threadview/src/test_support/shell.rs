use std::cell::RefCell;
use std::collections::{HashMap, HashSet};

use sidebar::{
    ActiveSpace, Command, CurrentChat, Error, Focus, Host, HostChoice, HostId, HostKind,
    HostSpaces, HostState, Mark, MoveTarget, PaneFocus, Project, ProjectId, ProjectTree, Row,
    RowActions, RowId, ScopeSync, SearchSource, SearchSpace, Sink, SpaceActions, SpaceList,
};
use slotview::SpaceAction;
use store::extensions::RowOpening;

use crate::catalog::extensions::Extensions;

pub(crate) struct Shell {
    pub(crate) hosts: RefCell<Vec<Host>>,
    pub(crate) spaces: RefCell<Vec<(Project, ProjectTree)>>,
    pub(crate) shown: RefCell<HostId>,
    pub(crate) active: RefCell<HashMap<HostId, ProjectId>>,
    pub(crate) sync: RefCell<ScopeSync>,
    pub(crate) current: RefCell<Option<RowId>>,
    pub(crate) actions: RefCell<Vec<SpaceAction>>,
    pub(crate) refusal: RefCell<Option<String>>,
    pub(crate) sent: RefCell<Vec<Command>>,
    pub(crate) opens: RefCell<RowOpening>,
    pub(crate) gone: RefCell<Option<String>>,
    pub(crate) opened: RefCell<HashSet<RowId>>,
}

impl Shell {
    pub(crate) fn new(spaces: Vec<(Project, Vec<Row>)>) -> Self {
        let mut hosts: Vec<Host> = spaces
            .iter()
            .map(|(project, _)| host(project.host.as_str()))
            .collect();
        hosts.dedup_by(|one, other| one.id == other.id);
        let shown = hosts.first().map(|host| host.id.clone());
        let active = spaces
            .iter()
            .rev()
            .map(|(project, _)| (project.host.clone(), project.id.clone()));
        let active = active.collect();
        let full = |rows| ProjectTree {
            rows,
            sync: ScopeSync::Ready,
            ..ProjectTree::default()
        };
        let spaces = spaces
            .into_iter()
            .map(|(project, rows)| (project, full(rows)));
        Self {
            spaces: RefCell::new(spaces.collect()),
            hosts: RefCell::new(hosts),
            shown: RefCell::new(shown.unwrap_or_else(|| HostId::from("here"))),
            active: RefCell::new(active),
            sync: RefCell::new(ScopeSync::Ready),
            current: RefCell::default(),
            actions: RefCell::default(),
            refusal: RefCell::default(),
            sent: RefCell::default(),
            opens: RefCell::new(RowOpening::Call),
            gone: RefCell::default(),
            opened: RefCell::default(),
        }
    }

    pub(crate) fn put(
        &self,
        space: &str,
        rows: &[Row],
    ) {
        let mut spaces = self.spaces.borrow_mut();
        let held = spaces.iter_mut();
        held.filter(|(project, _)| project.id.as_str() == space)
            .for_each(|(_, tree)| tree.rows = rows.to_vec());
    }

    pub(crate) fn reads(
        &self,
        sync: ScopeSync,
        rows: &[Row],
    ) {
        for (_, tree) in self.spaces.borrow_mut().iter_mut() {
            (tree.sync, tree.rows) = (sync, rows.to_vec());
        }
    }

    pub(crate) fn is(
        &self,
        state: HostState,
    ) {
        for host in self.hosts.borrow_mut().iter_mut() {
            host.state = state;
        }
    }
}

pub(crate) fn host(id: &str) -> Host {
    Host {
        id: HostId::from(id),
        name: id.to_owned(),
        kind: HostKind::Remote,
        state: HostState::Up,
        endpoint: None,
    }
}

pub(crate) fn project(
    host: &str,
    name: &str,
) -> Project {
    Project {
        id: ProjectId::from(name),
        name: name.to_owned(),
        mark: Mark::Fallback,
        host: HostId::from(host),
    }
}

impl SpaceList for Shell {
    fn projects(&self) -> Vec<Project> {
        self.projects_on(&self.shown.borrow())
    }
}

impl HostChoice for Shell {
    fn hosts(&self) -> Vec<Host> {
        self.hosts.borrow().clone()
    }

    fn shown_host(&self) -> Option<HostId> {
        Some(self.shown.borrow().clone())
    }
}

impl HostSpaces for Shell {
    fn sync_on(
        &self,
        _: &HostId,
    ) -> ScopeSync {
        *self.sync.borrow()
    }

    fn projects_on(
        &self,
        host: &HostId,
    ) -> Vec<Project> {
        let spaces = self.spaces.borrow();
        let on_it = spaces.iter().filter(|(project, _)| &project.host == host);
        on_it.map(|(project, _)| project.clone()).collect()
    }
}

impl ActiveSpace for Shell {
    fn active_project(&self) -> Option<ProjectId> {
        self.active.borrow().get(&self.shown.borrow()).cloned()
    }

    fn tree(
        &self,
        wanted: &ProjectId,
    ) -> ProjectTree {
        let spaces = self.spaces.borrow();
        let held = spaces.iter().find(|(project, _)| &project.id == wanted);
        held.map_or_default(|(_, tree)| tree.clone())
    }
}

impl CurrentChat for Shell {
    fn current_chat(&self) -> Option<RowId> {
        self.current.borrow().clone()
    }
}

impl PaneFocus for Shell {
    fn focus(&self) -> Focus {
        Focus::default()
    }

    fn can_start_terminal_thread(&self) -> bool {
        false
    }
}

impl RowActions for Shell {
    fn move_targets(
        &self,
        _: &RowId,
    ) -> Vec<MoveTarget> {
        Vec::new()
    }
}

impl SpaceActions for Shell {
    fn space_actions(
        &self,
        _: &ProjectId,
    ) -> Vec<SpaceAction> {
        self.actions.borrow().clone()
    }
}

fn searched(
    host: &Host,
    project: &Project,
    tree: &ProjectTree,
) -> SearchSpace {
    SearchSpace {
        host: host.clone(),
        project: project.clone(),
        rows: tree.rows.clone(),
    }
}

impl SearchSource for Shell {
    fn search_spaces(&self) -> Vec<SearchSpace> {
        let spaces = self.spaces.borrow();
        let hosts = self.hosts.borrow();
        let shown = spaces.iter().filter_map(|(project, tree)| {
            let host = hosts.iter().find(|host| host.id == project.host)?;
            Some(searched(host, project, tree))
        });
        shown.collect()
    }
}

impl Extensions for Shell {
    fn row_opening(
        &self,
        _: (&RowId, &str, &str),
    ) -> Result<RowOpening, Error> {
        Ok(self.opens.borrow().clone())
    }

    fn dialog_gone(
        &self,
        _: (&str, &str),
    ) -> Option<String> {
        self.gone.borrow().clone()
    }
}

impl Sink for Shell {
    fn dispatch(
        &self,
        command: Command,
    ) -> Result<(), Error> {
        self.sent.borrow_mut().push(command.clone());
        if let Some(reason) = self.refusal.borrow().clone() {
            return Err(Error::Refused { reason });
        }
        match command {
            Command::SelectHost(host) => {
                self.shown.replace(host);
            },
            Command::SelectProject(space) => {
                let host = self.shown.borrow().clone();
                self.active.borrow_mut().insert(host, space);
            },
            _ => {},
        }
        Ok(())
    }
}
