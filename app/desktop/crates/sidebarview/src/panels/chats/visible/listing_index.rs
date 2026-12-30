use std::collections::HashMap;
use std::rc::Rc;

use sidebar::{Attention, Project, ProjectId, ProjectTree, Row, RowId};

pub(crate) type Listed = Rc<[(Project, ProjectTree)]>;

#[derive(Debug)]
pub(crate) struct ListingIndex {
    spaces: Listed,
    attention: HashMap<ProjectId, Attention>,
    places: HashMap<RowId, (usize, usize)>,
}

impl ListingIndex {
    pub(super) fn of(spaces: Listed) -> Self {
        let attention = spaces
            .iter()
            .map(|(project, tree)| (project.id.clone(), Attention::worst(&tree.rows)))
            .collect();
        let places = spaces.iter().enumerate().flat_map(places_in).collect();
        Self {
            spaces,
            attention,
            places,
        }
    }

    pub(super) fn spaces(&self) -> Listed {
        Listed::clone(&self.spaces)
    }

    pub(crate) fn attention(
        &self,
        project: &ProjectId,
    ) -> Attention {
        self.attention.get(project).copied().unwrap_or_default()
    }

    pub(crate) fn row(
        &self,
        id: &RowId,
    ) -> Option<&Row> {
        let (space, row) = *self.places.get(id)?;
        self.spaces.get(space)?.1.rows.get(row)
    }
}

fn places_in(
    (space, (_, tree)): (usize, &(Project, ProjectTree))
) -> impl Iterator<Item = (RowId, (usize, usize))> {
    let rows = tree.rows.iter().enumerate();
    rows.map(move |(row, held)| (held.id.clone(), (space, row)))
}

#[cfg(test)]
mod tests {
    use sidebar::{DemoShell, RowKind, SpaceList as _};

    use super::*;

    fn one_space() -> Listed {
        let project: Project = DemoShell::rich().projects().remove(0);
        let mut row = Row::new("r", RowKind::Folder, 0, "r");
        row.attention = Attention::Waiting;
        let tree = ProjectTree {
            rows: vec![row],
            ..ProjectTree::default()
        };
        Listed::from(vec![(project, tree)])
    }

    #[test]
    fn a_row_and_a_space_are_answered_from_the_listing_it_was_made_of() {
        let index = ListingIndex::of(one_space());
        let space = ProjectId::from("inv");
        assert_eq!(index.attention(&space), Attention::Waiting);
        let found = index.row(&RowId::from("r")).map(|row| row.label.as_str());
        assert_eq!(found, Some("r"));
        assert_eq!(index.row(&RowId::from("gone")), None);
    }
}
