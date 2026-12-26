use std::sync::mpsc;

use crate::system::automation::drive::outcome::Outcome;
use crate::system::automation::report::wire::request::Request;

#[derive(Debug)]
pub(crate) struct Job {
    pub(crate) request: Request,
    pub(crate) reply: mpsc::Sender<Outcome>,
}
