use serde::Deserialize;

use crate::extensions::declaration::declared::command::when::When;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct IdeTab {
    pub id: String,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub icon: String,
    #[serde(default)]
    pub entry: String,
    #[serde(default)]
    pub when: When,
    #[serde(default)]
    pub fixed: bool,
    #[serde(default)]
    pub narrow: String,
}
