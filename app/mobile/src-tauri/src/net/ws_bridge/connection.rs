pub(in crate::net::ws_bridge) mod manager;
pub(in crate::net::ws_bridge) mod session;

use tokio::sync::{mpsc, oneshot};
use tokio_tungstenite::tungstenite::Message;

pub(in crate::net::ws_bridge) struct Connection {
    pub(super) generation: u64,
    pub(super) window_label: String,
    pub(super) host_id: Option<String>,
    pub(super) tx: mpsc::UnboundedSender<Message>,
    pub(super) _cancel: oneshot::Sender<()>,
}
