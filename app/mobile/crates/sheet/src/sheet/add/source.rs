use serde::{Deserialize, Serialize};

use crate::shape::icon::Icon;
use crate::sheet::add::opens::Opens;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Source {
    pub id: String,
    pub title: String,
    pub icon: Option<Icon>,
    pub opens: Opens,
}
