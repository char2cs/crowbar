use sidebar::ProjectId;

use crate::page::place::Place;

#[derive(Debug, Clone, PartialEq, Eq, Hash)]
pub(crate) struct Spot {
    pub(crate) space: ProjectId,
    pub(crate) place: Place,
}
