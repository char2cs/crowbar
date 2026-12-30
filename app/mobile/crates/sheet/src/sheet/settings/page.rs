use serde::{Deserialize, Serialize};

use crate::part::button::Button;
use crate::sheet::settings::section::Section;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Page {
    pub id: String,
    pub title: String,
    pub detail: Option<String>,
    pub sections: Vec<Section>,
    pub buttons: Vec<Button>,
}
