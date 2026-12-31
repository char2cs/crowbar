use serde::{Deserialize, Serialize};

use crate::phone::route::place::Place;
use crate::phone::route::thread::Thread;

#[derive(Debug, Clone, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(default)]
pub(crate) struct Stop {
    pub(super) place: Place,
    pub(super) space: Option<String>,
    pub(super) path: Vec<String>,
    pub(super) level: u16,
    pub(super) thread: Option<Thread>,
    pub(super) tab: Option<String>,
}
