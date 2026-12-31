use std::cell::{Cell, RefCell};

use gradient::SpaceTheme;
use keymap::Keymap;
use settings::LookChoice;
use sidebar::{
    ActiveSpace, Command, DemoShell, Error, Host, HostChoice, HostId, HostSpaces, Project,
    ProjectId, ProjectTree, ScopeSync, Sink,
};

use crate::phone::shown::hosts::Hosts;

pub(crate) struct Desk {
    demo: DemoShell,
    shown: RefCell<Option<HostId>>,
    pub(crate) paired: Cell<usize>,
    pub(crate) asked: RefCell<Vec<Command>>,
    pub(crate) woken: Cell<usize>,
    pub(crate) mode: Cell<Option<&'static str>>,
    pub(crate) chord: Cell<Option<&'static str>>,
}

impl Desk {
    pub(crate) fn of(demo: DemoShell) -> Self {
        Self {
            shown: RefCell::new(demo.shown_host()),
            paired: Cell::new(usize::MAX),
            asked: RefCell::default(),
            woken: Cell::default(),
            mode: Cell::default(),
            chord: Cell::default(),
            demo,
        }
    }
}

impl HostChoice for Desk {
    fn hosts(&self) -> Vec<Host> {
        let hosts = self.demo.hosts().into_iter();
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
        self.demo.sync_on(host)
    }

    fn projects_on(
        &self,
        host: &HostId,
    ) -> Vec<Project> {
        self.demo.projects_on(host)
    }
}

impl ActiveSpace for Desk {
    fn active_project(&self) -> Option<ProjectId> {
        let is_at_home = self.shown_host() == self.demo.shown_host();
        self.demo.active_project().filter(|_| is_at_home)
    }

    fn tree(
        &self,
        project: &ProjectId,
    ) -> ProjectTree {
        self.demo.tree(project)
    }
}

impl Sink for Desk {
    fn dispatch(
        &self,
        command: Command,
    ) -> Result<(), Error> {
        self.asked.borrow_mut().push(command.clone());
        if let Command::SelectHost(host) = &command {
            self.shown.replace(Some(host.clone()));
        }
        self.demo.dispatch(command)
    }
}

impl Hosts for Desk {
    fn theme(
        &self,
        _: Option<&str>,
    ) -> SpaceTheme {
        SpaceTheme::default()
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

    fn come_back(&self) {
        self.woken.update(|woken| woken + 1);
    }
}
