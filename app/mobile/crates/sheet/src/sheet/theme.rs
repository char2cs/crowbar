pub(crate) mod amount;
pub(crate) mod colors;
pub(crate) mod dot;
pub(crate) mod theme_step;

use serde::{Deserialize, Serialize};

use crate::request::scheme::Scheme;
use crate::sheet::theme::colors::Colors;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Theme {
    pub title: String,
    pub scheme: Scheme,
    pub colors: Option<Colors>,
}
