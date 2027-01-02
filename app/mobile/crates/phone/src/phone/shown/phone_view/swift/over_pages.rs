mod capsule;
mod notes;
mod running;

use std::rc::Rc;

use sheet::{Note, Request, Running};

#[derive(Debug, Default)]
pub(crate) struct OverPages {
    pub(crate) look: Option<Request>,
    pub(crate) glass: Option<Request>,
    pub(crate) capsule: Option<Request>,
    pub(crate) notes: Vec<Note>,
    pub(crate) running: Option<Rc<Running>>,
    pub(crate) card: Option<Request>,
}
