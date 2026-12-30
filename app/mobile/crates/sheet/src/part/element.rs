pub(crate) mod element_role;
pub(crate) mod element_state;

use serde::{Deserialize, Serialize};

use crate::part::element::element_role::ElementRole;
use crate::part::element::element_state::ElementState;
use crate::shape::frame::Frame;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Element {
    pub id: String,
    pub frame: Frame,
    pub label: String,
    pub role: ElementRole,
    pub value: Option<String>,
    pub states: Vec<ElementState>,
}
