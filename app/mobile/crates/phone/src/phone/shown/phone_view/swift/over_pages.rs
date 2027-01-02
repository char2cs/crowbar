mod capsule;
mod notes;

use sheet::{Note, Request};

#[derive(Debug, Default)]
pub(crate) struct OverPages {
    pub(crate) look: Option<Request>,
    pub(crate) glass: Option<Request>,
    pub(crate) capsule: Option<Request>,
    pub(crate) notes: Vec<Note>,
}
