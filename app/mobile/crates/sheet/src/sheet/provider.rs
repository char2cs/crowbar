use serde::{Deserialize, Serialize};

use crate::part::choice::Choice;
use crate::shape::icon::Icon;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Provider {
    pub id: String,
    pub title: String,
    pub icon: Option<Icon>,
    pub models: Vec<Choice>,
}
