pub(crate) mod control;
pub(crate) mod page;
pub(crate) mod row;
pub(crate) mod section;
pub(crate) mod tone;

use serde::{Deserialize, Serialize};

use crate::sheet::settings::page::Page;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Settings {
    pub pages: Vec<Page>,
}
