use serde::{Deserialize, Serialize};

use crate::part::group::Group;
use crate::part::role::Role;
use crate::shape::icon::Icon;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Entry {
    pub id: String,
    pub title: String,
    pub detail: Option<String>,
    pub icon: Option<Icon>,
    pub role: Role,
    pub enabled: bool,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub groups: Vec<Group<Entry>>,
}
