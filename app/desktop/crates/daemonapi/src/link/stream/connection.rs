use tokio::sync::{mpsc, oneshot};

use crate::error::Error;

#[derive(Debug)]
pub struct Connection {
    pub incoming: mpsc::Receiver<String>,
    pub outgoing: mpsc::UnboundedSender<String>,
    pub refusal: oneshot::Receiver<Error>,
}
