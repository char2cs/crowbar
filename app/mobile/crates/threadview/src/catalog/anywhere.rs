use sidebar::{HostId, Project, ProjectId, Row, RowId};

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
