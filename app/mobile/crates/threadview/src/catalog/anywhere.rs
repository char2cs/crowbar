use sidebar::{HostId, Project, ProjectId, Row, RowId, ScopeSync};

use crate::catalog::shelf::Shelf;

impl Shelf {
    pub(crate) fn host_of(
        &self,
        space: &ProjectId,
    ) -> Option<HostId> {
        self.found(space).map(|space| space.host)
    }

    pub(super) fn found(
        &self,
        space: &ProjectId,
    ) -> Option<Project> {
        let mut spaces = self.everywhere();
        spaces.find(|one| &one.id == space)
    }

    pub(crate) fn listed(
        &mut self,
        row: &RowId,
    ) -> Option<(ProjectId, Row)> {
        let shown = self.active().map(|space| space.id.clone());
        let spaces = self.everywhere().map(|space| space.id);
        let all: Vec<ProjectId> = shown.into_iter().chain(spaces).collect();
        all.into_iter().find_map(|space| {
            let held = self.row(&space, row)?;
            Some((space, held))
        })
    }

    pub(crate) fn every_row(&mut self) -> Option<Vec<RowId>> {
        let mut hosts = self.data().hosts().into_iter();
        let is_read = hosts.all(|host| self.data().sync_on(&host.id) == ScopeSync::Ready);
        let spaces: Vec<ProjectId> = self.everywhere().map(|space| space.id).collect();
        let trees = spaces.iter().map(|space| self.tree(space));
        let trees: Vec<_> = trees.collect();
        let is_whole = trees.iter().all(|tree| tree.sync == ScopeSync::Ready);
        let rows = trees.iter().flat_map(|tree| &tree.rows);
        (is_read && is_whole).then(|| rows.map(|row| row.id.clone()).collect())
    }

    fn everywhere(&self) -> impl Iterator<Item = Project> {
        let hosts = self.data().hosts().into_iter();
        hosts.flat_map(|host| self.data().projects_on(&host.id))
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use super::*;
    use crate::test_support::rows::{home, thread};
    use crate::test_support::shell::{Shell, project};

    #[test]
    fn a_space_and_a_row_of_another_computer_are_found() {
        let far = vec![thread("deploy", 0, "Deploy")];
        let spaces = vec![
            (project("here", "home"), home()),
            (project("box", "work"), far),
        ];
        let mut shelf = Shelf::new(Rc::new(Shell::new(spaces)));
        let work = ProjectId::from("work");
        assert_eq!(shelf.host_of(&work), Some(HostId::from("box")));
        assert_eq!(shelf.name_of(&work), "work");
        for (row, space) in [
            ("deploy", Some("work")),
            ("map", Some("home")),
            ("no", None),
        ] {
            let listed = shelf.listed(&RowId::from(row));
            assert_eq!(listed.map(|(space, _)| space), space.map(ProjectId::from));
        }
    }
}
