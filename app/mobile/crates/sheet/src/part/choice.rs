use serde::{Deserialize, Serialize};

use crate::shape::icon::Icon;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Choice {
    pub id: String,
    pub title: String,
    pub detail: Option<String>,
    pub icon: Option<Icon>,
}
