use std::sync::mpsc;

use crate::automation::outcome::Outcome;
use crate::automation::wire::request::Request;

#[derive(Debug)]
pub(crate) struct Job {
    pub(crate) request: Request,
    pub(crate) reply: mpsc::Sender<Outcome>,
}
