use std::cell::{Cell, RefCell};

use sidebar::{
    ActiveSpace, Changes, ChangesSource, Command, CurrentChat, DemoShell, Error, ExtensionPanels,
    FileAccess, FileRow, FileTreeViewSource, FilesSource, Focus, FolderIcons, FolderPhase,
    FolderSource, Host, HostChoice, HostId, HostSpaces, Mark, MergeBox, MoveTarget, Notice,
    PaneFocus, PanelContext, PanelEntry, Project, ProjectId, ProjectTree, ReviewWait, Row,
    RowActions, RowId, RunningAgent, ScopeSync, SearchSource, SearchSpace, SpaceActions, SpaceList,
};

fn refusal(reason: &str) -> Error {
    Error::Refused {
        reason: reason.to_owned(),
    }
}

type Filled = Vec<(ProjectId, Vec<Row>)>;

pub(crate) struct Recorder {
    data: DemoShell,
    sent: RefCell<Vec<Command>>,
    refused: RefCell<Option<(Command, &'static str)>>,
    searches: Cell<usize>,
    trees: Cell<usize>,
    files_listed: Cell<usize>,
    changes_listed: Cell<usize>,
    files_stamp: Cell<Option<u64>>,
    changes_stamp: Cell<Option<u64>>,
    lists: Cell<usize>,
    revision: Cell<Option<u64>>,
    host: RefCell<Option<HostId>>,
    elsewhere: RefCell<Vec<SearchSpace>>,
    filled: RefCell<Filled>,
    noticed: RefCell<Vec<(ProjectId, Notice)>>,
    lent: RefCell<Vec<Project>>,
    loading: RefCell<Vec<HostId>>,
}

impl Recorder {
    pub(crate) fn new(data: DemoShell) -> Self {
        Self {
            data,
            sent: RefCell::new(Vec::new()),
            refused: RefCell::new(None),
            searches: Cell::new(0),
            trees: Cell::new(0),
            files_listed: Cell::new(0),
            changes_listed: Cell::new(0),
            files_stamp: Cell::new(None),
            changes_stamp: Cell::new(None),
            lists: Cell::new(0),
            revision: Cell::new(None),
            host: RefCell::new(None),
            elsewhere: RefCell::new(Vec::new()),
            filled: RefCell::new(Vec::new()),
            noticed: RefCell::new(Vec::new()),
            lent: RefCell::new(Vec::new()),
            loading: RefCell::new(Vec::new()),
        }
    }

    pub(crate) fn sent(&self) -> Vec<Command> {
        self.sent.borrow().clone()
    }

    pub(crate) fn searches(&self) -> usize {
        self.searches.get()
    }

    pub(crate) fn trees_read(&self) -> usize {
        self.trees.get()
    }

    pub(crate) fn files_read(&self) -> usize {
        self.files_listed.get()
    }

    pub(crate) fn changes_read(&self) -> usize {
        self.changes_listed.get()
    }

    pub(crate) fn at_files_stamp(
        &self,
        stamp: u64,
    ) {
        self.files_stamp.set(Some(stamp));
    }

    pub(crate) fn at_changes_stamp(
        &self,
        stamp: u64,
    ) {
        self.changes_stamp.set(Some(stamp));
    }

    pub(crate) fn projects_listed(&self) -> usize {
        self.lists.get()
    }

    pub(crate) fn at_revision(
        &self,
        revision: u64,
    ) {
        self.revision.set(Some(revision));
    }

    pub(crate) fn show_host(
        &self,
        host: &str,
    ) {
        *self.host.borrow_mut() = Some(HostId::from(host));
    }

    pub(crate) fn also_search(
        &self,
        space: SearchSpace,
    ) {
        self.elsewhere.borrow_mut().push(space);
    }

    pub(crate) fn fill(
        &self,
        space: &str,
        rows: Vec<Row>,
    ) {
        let space = ProjectId::from(space);
        self.filled.borrow_mut().push((space, rows));
    }

    pub(crate) fn lend(
        &self,
        host: &str,
        space: &str,
    ) {
        self.lent.borrow_mut().push(Project {
            id: ProjectId::from(space),
            name: space.to_owned(),
            mark: Mark::Fallback,
            host: HostId::from(host),
        });
    }

    pub(crate) fn keep_loading(
        &self,
        host: &str,
    ) {
        self.loading.borrow_mut().push(HostId::from(host));
    }

    pub(crate) fn finish_loading(&self) {
        self.loading.borrow_mut().clear();
    }

    pub(crate) fn notice(
        &self,
        space: &str,
        notice: Notice,
    ) {
        let space = ProjectId::from(space);
        self.noticed.borrow_mut().push((space, notice));
    }

    pub(crate) fn refuse(
        &self,
        command: Command,
        reason: &'static str,
    ) {
        *self.refused.borrow_mut() = Some((command, reason));
    }
}

impl sidebar::Sink for Recorder {
    fn dispatch(
        &self,
        command: Command,
    ) -> Result<(), Error> {
        self.sent.borrow_mut().push(command.clone());
        let refused = self.refused.borrow().clone();
        if let Some((_, reason)) = refused.filter(|(held, _)| held == &command) {
            return Err(refusal(reason));
        }
        self.data.dispatch(command)
    }
}

impl HostSpaces for Recorder {
    fn sync_on(
        &self,
        host: &HostId,
    ) -> ScopeSync {
        if self.loading.borrow().contains(host) {
            return ScopeSync::Pending;
        }
        self.data.sync_on(host)
    }

    fn projects_on(
        &self,
        host: &HostId,
    ) -> Vec<Project> {
        let mut projects = self.data.projects_on(host);
        let lent = self.lent.borrow();
        projects.extend(lent.iter().filter(|project| &project.host == host).cloned());
        projects
    }
}

impl SpaceList for Recorder {
    fn projects(&self) -> Vec<Project> {
        self.lists.set(self.lists.get() + 1);
        let mut projects = self.data.projects();
        let shown = self.shown_host();
        let lent = self.lent.borrow();
        let here = lent
            .iter()
            .filter(|space| Some(&space.host) == shown.as_ref());
        projects.extend(here.cloned());
        projects
    }

    fn revision(&self) -> Option<u64> {
        self.revision.get()
    }
}

impl SearchSource for Recorder {
    fn search_spaces(&self) -> Vec<SearchSpace> {
        self.searches.set(self.searches.get() + 1);
        let mut spaces = self.data.search_spaces();
        spaces.extend(self.elsewhere.borrow().iter().cloned());
        spaces
    }
}

impl HostChoice for Recorder {
    fn hosts(&self) -> Vec<Host> {
        self.data.hosts()
    }

    fn shown_host(&self) -> Option<HostId> {
        let shown = self.host.borrow().clone();
        shown.or_else(|| self.data.shown_host())
    }
}

impl ReviewWait for Recorder {
    fn awaits_review(&self) -> bool {
        self.data.awaits_review()
    }
}

impl ActiveSpace for Recorder {
    fn active_project(&self) -> Option<ProjectId> {
        self.data.active_project()
    }

    fn tree(
        &self,
        project: &ProjectId,
    ) -> ProjectTree {
        self.trees.set(self.trees.get() + 1);
        let mut tree = self.data.tree(project);
        let filled = self.filled.borrow();
        if let Some((_, rows)) = filled.iter().find(|(space, _)| space == project) {
            tree.rows.clone_from(rows);
        }
        let noticed = self.noticed.borrow();
        let notice = noticed.iter().find(|(space, _)| space == project);
        tree.notice = notice.map(|(_, notice)| notice.clone()).or(tree.notice);
        tree
    }
}

impl sidebar::Requests for Recorder {
    fn icon_busy(
        &self,
        target: &sidebar::IconTarget,
    ) -> bool {
        self.data.icon_busy(target)
    }

    fn adding(
        &self,
        folder: &str,
    ) -> bool {
        self.data.adding(folder)
    }
}

impl CurrentChat for Recorder {}

impl ExtensionPanels for Recorder {
    fn extension_panels(&self) -> Vec<PanelEntry> {
        self.data.extension_panels()
    }

    fn panel_context(&self) -> PanelContext {
        self.data.panel_context()
    }
}

impl PaneFocus for Recorder {
    fn focus(&self) -> Focus {
        self.data.focus()
    }

    fn running_agents(&self) -> Vec<RunningAgent> {
        self.data.running_agents()
    }

    fn can_start_terminal_thread(&self) -> bool {
        self.data.can_start_terminal_thread()
    }
}

impl RowActions for Recorder {
    fn move_targets(
        &self,
        row: &RowId,
    ) -> Vec<MoveTarget> {
        self.data.move_targets(row)
    }

    fn serves(
        &self,
        command: &Command,
    ) -> bool {
        self.data.serves(command)
    }

    fn can_remove_folder(
        &self,
        path: &str,
    ) -> bool {
        self.data.can_remove_folder(path)
    }
}

impl FolderIcons for Recorder {
    fn folder_icon(
        &self,
        project: &ProjectId,
        owner: &str,
    ) -> Option<sidebar::FolderIcon> {
        self.data.folder_icon(project, owner)
    }
}

impl SpaceActions for Recorder {
    fn space_actions(
        &self,
        project: &ProjectId,
    ) -> Vec<slotview::SpaceAction> {
        self.data.space_actions(project)
    }
}

impl FilesSource for Recorder {
    fn files(&self) -> Vec<FileRow> {
        self.files_listed.set(self.files_listed.get() + 1);
        self.data.files()
    }

    fn files_stamp(&self) -> Option<u64> {
        self.files_stamp.get()
    }
}

impl FileTreeViewSource for Recorder {}

impl ChangesSource for Recorder {
    fn changes(&self) -> Changes {
        self.changes_listed.set(self.changes_listed.get() + 1);
        self.data.changes()
    }

    fn changes_stamp(&self) -> Option<u64> {
        self.changes_stamp.get()
    }

    fn merge_box(&self) -> Option<MergeBox> {
        self.data.merge_box()
    }
}

impl FileAccess for Recorder {}

impl FolderSource for Recorder {
    fn folder_phase(&self) -> FolderPhase {
        self.data.folder_phase()
    }

    fn files_chat(&self) -> Option<String> {
        self.data.files_chat()
    }

    fn workspace_root(&self) -> Option<String> {
        self.data.workspace_root()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_files_and_the_changes_are_counted_per_read_and_stamped_as_told() {
        let recorder = Recorder::new(DemoShell::reference());
        assert_eq!(
            (recorder.files_stamp(), recorder.changes_stamp()),
            (None, None)
        );
        recorder.files();
        recorder.files();
        recorder.changes();
        assert_eq!((recorder.files_read(), recorder.changes_read()), (2, 1));
        recorder.at_files_stamp(7);
        recorder.at_changes_stamp(9);
        assert_eq!(
            (recorder.files_stamp(), recorder.changes_stamp()),
            (Some(7), Some(9))
        );
    }
}
