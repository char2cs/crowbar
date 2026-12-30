use std::collections::HashMap;
use std::rc::Rc;

use sidebar::{Project, ProjectId, ProjectTree, Row, RowId};

use crate::catalog::computer::Computer;
use crate::catalog::source::Source;

pub(crate) struct Shelf {
    data: Rc<dyn Source>,
    computer: Computer,
    spaces: Vec<Project>,
    active: Option<ProjectId>,
    current: Option<RowId>,
    trees: HashMap<ProjectId, Rc<ProjectTree>>,
}

impl Shelf {
    pub(crate) fn new(data: Rc<dyn Source>) -> Self {
        let computer = Computer::shown(&*data);
        let spaces = data.projects();
        let active = data.active_project();
        let current = data.current_chat();
        Self {
            data,
            computer,
            spaces,
            active,
            current,
            trees: HashMap::new(),
        }
    }

    pub(crate) fn refresh(&mut self) {
        *self = Self::new(Rc::clone(&self.data));
    }

    pub(crate) fn data(&self) -> &Rc<dyn Source> {
        &self.data
    }

    pub(crate) fn computer(&self) -> &Computer {
        &self.computer
    }

    pub(crate) fn spaces(&self) -> &[Project] {
        &self.spaces
    }

    pub(crate) fn current(&self) -> Option<&RowId> {
        self.current.as_ref()
    }

    pub(crate) fn at(&self) -> usize {
        self.spaces
            .iter()
            .position(|space| Some(&space.id) == self.active.as_ref())
            .unwrap_or(0)
    }

    pub(crate) fn active(&self) -> Option<&Project> {
        self.spaces.get(self.at())
    }

    pub(crate) fn name_of(
        &self,
        space: &ProjectId,
    ) -> String {
        let held = self.spaces.iter().find(|one| &one.id == space).cloned();
        let held = held.or_else(|| self.found(space));
        held.map_or_else(String::new, |one| one.name)
    }

    pub(crate) fn tree(
        &mut self,
        space: &ProjectId,
    ) -> Rc<ProjectTree> {
        let data = &self.data;
        let read = || Rc::new(data.tree(space));
        Rc::clone(self.trees.entry(space.clone()).or_insert_with(read))
    }

    pub(crate) fn row(
        &mut self,
        space: &ProjectId,
        row: &RowId,
    ) -> Option<Row> {
        let tree = self.tree(space);
        tree.rows.iter().find(|held| &held.id == row).cloned()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::rows::{home, thread};
    use crate::test_support::shell::{Shell, project};

    fn shelf() -> (Rc<Shell>, Shelf) {
        let spaces = ["home", "work"].map(|name| (project("here", name), home()));
        let shell = Rc::new(Shell::new(spaces.to_vec()));
        let shelf = Shelf::new(Rc::clone(&shell) as _);
        (shell, shelf)
    }

    #[test]
    fn it_knows_its_spaces_by_place_and_by_name() {
        let (shell, mut shelf) = shelf();
        assert_eq!((shelf.at(), shelf.spaces().len()), (0, 2));
        assert_eq!(shelf.name_of(&ProjectId::from("work")), "work");
        assert_eq!(shelf.name_of(&ProjectId::from("gone")), "");
        let host = shell.shown.borrow().clone();
        let work = ProjectId::from("work");
        shell.active.borrow_mut().insert(host, work.clone());
        shelf.refresh();
        assert_eq!(shelf.at(), 1);
        assert_eq!(shelf.active().map(|space| &space.id), Some(&work));
    }

    #[test]
    fn a_tree_is_read_once_until_it_is_refreshed() {
        let (shell, mut shelf) = shelf();
        let (space, row) = (ProjectId::from("home"), RowId::from("new"));
        assert_eq!(shelf.row(&space, &row), None);
        shell.put("home", &[thread("new", 0, "New")]);
        assert_eq!(shelf.row(&space, &row), None);
        shelf.refresh();
        assert_eq!(
            shelf.row(&space, &row).map(|row| row.label),
            Some("New".to_owned())
        );
    }
}
