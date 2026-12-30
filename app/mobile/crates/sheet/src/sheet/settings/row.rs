use serde::{Deserialize, Serialize};

use crate::part::entry::Entry;
use crate::part::group::Group;
use crate::shape::icon::Icon;
use crate::sheet::settings::control::Control;
use crate::sheet::settings::tone::Tone;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Row {
    pub id: String,
    pub title: String,
    pub detail: Option<String>,
    pub icon: Option<Icon>,
    pub tone: Tone,
    pub controls: Vec<Control>,
    pub menu: Vec<Group<Entry>>,
}
