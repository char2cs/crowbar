use serde::{Deserialize, Serialize};

use crate::part::button::Button;
use crate::request::field::Field;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Alert {
    pub id: String,
    pub title: String,
    pub message: Option<String>,
    pub field: Option<Field>,
    pub buttons: Vec<Button>,
}
