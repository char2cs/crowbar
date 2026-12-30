use sidebar::{ProjectId, RowId};

const SPACE: &str = "space";
const ROW: &str = "row";
const WORKING: &str = "working";
const FOUND: &str = "found";
const PARTS: usize = 3;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Thing {
    Space(ProjectId),
    Row(ProjectId, RowId),
    Working(ProjectId, RowId),
    FoundSpace(ProjectId),
    Found(ProjectId, RowId),
    Back,
    Lot,
    Other(String),
}

impl Thing {
    pub(crate) fn id(&self) -> String {
        let of_row = |kind: &str, space: &ProjectId, row: &RowId| {
            format!("{kind} {} {}", space.as_str(), row.as_str())
        };
        match self {
            Self::Space(space) => format!("{SPACE} {}", space.as_str()),
            Self::Row(space, row) => of_row(ROW, space, row),
            Self::Working(space, row) => of_row(WORKING, space, row),
            Self::FoundSpace(space) => format!("{FOUND} {}", space.as_str()),
            Self::Found(space, row) => of_row(FOUND, space, row),
            Self::Back => "back".to_owned(),
            Self::Lot => "lot".to_owned(),
            Self::Other(id) => id.clone(),
        }
    }

    pub(crate) fn named(id: &str) -> Option<Self> {
        let mut parts = id.splitn(PARTS, ' ');
        let (kind, space, row) = (parts.next()?, parts.next()?, parts.next());
        let space = ProjectId::from(space);
        match (kind, row) {
            (SPACE, None) => Some(Self::Space(space)),
            (ROW, Some(row)) => Some(Self::Row(space, RowId::from(row))),
            (WORKING, Some(row)) => Some(Self::Working(space, RowId::from(row))),
            (FOUND, None) => Some(Self::FoundSpace(space)),
            (FOUND, Some(row)) => Some(Self::Found(space, RowId::from(row))),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_thing_that_is_held_is_found_again_by_its_name() {
        let (space, row) = (ProjectId::from("p1"), RowId::from("folder:/a b"));
        let cases = [
            Thing::Space(space.clone()),
            Thing::Row(space.clone(), row.clone()),
            Thing::Working(space.clone(), row.clone()),
            Thing::FoundSpace(space.clone()),
            Thing::Found(space, row),
        ];
        for thing in cases {
            assert_eq!(Thing::named(&thing.id()), Some(thing));
        }
    }

    #[test]
    fn what_has_no_menu_is_not_found_by_a_name() {
        for thing in [Thing::Back, Thing::Lot, Thing::Other("search".to_owned())] {
            assert_eq!(Thing::named(&thing.id()), None, "{thing:?}");
        }
    }
}
