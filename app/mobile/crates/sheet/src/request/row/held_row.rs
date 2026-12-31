use serde::{Deserialize, Serialize};

use crate::part::entry::Entry;
use crate::part::group::Group;
use crate::shape::frame::Frame;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct HeldRow {
    pub id: String,
    pub frame: Frame,
    pub corner: f32,
    pub groups: Vec<Group<Entry>>,
    pub movable: bool,
}
