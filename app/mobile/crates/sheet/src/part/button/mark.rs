use serde::{Deserialize, Serialize};

use crate::part::button::symbol::Symbol;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Mark {
    pub symbol: Symbol,
    pub share: f32,
}
