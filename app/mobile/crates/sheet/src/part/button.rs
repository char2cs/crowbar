pub(crate) mod drawn;
pub(crate) mod face;
pub(crate) mod glass_button;
pub(crate) mod mark;
pub(crate) mod symbol;

use serde::{Deserialize, Serialize};

use crate::part::role::Role;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Button {
    pub id: String,
    pub title: String,
    pub role: Role,
    pub enabled: bool,
}
