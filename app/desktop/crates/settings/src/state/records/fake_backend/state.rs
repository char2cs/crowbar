use std::collections::BTreeMap;

use crate::schema::CardSource;
use crate::state::records::Card;
use crate::state::records::PermissionSheet;
use crate::state::records::RecordCommand;
use crate::state::records::Records;
use crate::state::records::Review;
use crate::state::records::ReviewPurpose;
use crate::values::Listener;
use crate::values::Snapshot;

#[derive(Default)]
pub(crate) struct State {
    pub(crate) snapshot: Snapshot,
    pub(crate) records: BTreeMap<String, Records>,
    pub(crate) reviews: BTreeMap<(String, ReviewPurpose), Review>,
    pub(crate) permissions: BTreeMap<String, PermissionSheet>,
    pub(crate) cards: BTreeMap<CardSource, Vec<Card>>,
    pub(crate) invoked: Vec<String>,
    pub(crate) commands: Vec<(String, String, RecordCommand)>,
    pub(crate) refusing: bool,
    pub(crate) listeners: BTreeMap<u64, Listener>,
    pub(crate) next_listener: u64,
}
