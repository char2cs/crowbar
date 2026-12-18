use std::collections::{BTreeMap, BTreeSet};

use protocol::PaneId;

use crate::identity::space_id::SpaceId;
use crate::layout::history::arrangement::Arrangement;
use crate::layout::tab::pane_instance::PaneInstance;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct UndoStep {
    pub(crate) arrangement: Arrangement,
    pub(crate) parked: BTreeMap<PaneId, PaneInstance>,
    pub(crate) spaces: BTreeSet<SpaceId>,
}
