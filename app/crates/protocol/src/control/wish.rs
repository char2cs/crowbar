pub(crate) mod answer;
pub(crate) mod ask;
pub(crate) mod part;

use serde::{Deserialize, Serialize};

use crate::control::wish::ask::add_wish::AddWish;
use crate::control::wish::ask::confirm_wish::ConfirmWish;
use crate::control::wish::ask::menu_wish::MenuWish;
use crate::control::wish::ask::models_wish::ModelsWish;
use crate::control::wish::ask::name_wish::NameWish;
use crate::control::wish::ask::places_wish::PlacesWish;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum Wish {
    Models(ModelsWish),
    Add(AddWish),
    Menu(MenuWish),
    Places(PlacesWish),
    Name(NameWish),
    Confirm(ConfirmWish),
}
