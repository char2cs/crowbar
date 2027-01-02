pub(crate) mod add;
pub(crate) mod models;
pub(crate) mod places;
pub(crate) mod places_note;
pub(crate) mod provider;
pub(crate) mod settings;
pub(crate) mod theme;

use serde::{Deserialize, Serialize};

use crate::sheet::add::Add;
use crate::sheet::models::Models;
use crate::sheet::places::Places;
use crate::sheet::settings::Settings;
use crate::sheet::theme::Theme;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum Sheet {
    Models(Models),
    Add(Add),
    Settings(Settings),
    Theme(Theme),
    Places(Places),
}
