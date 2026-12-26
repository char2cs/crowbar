use tokio::sync::{mpsc, oneshot};
use tokio_tungstenite::tungstenite::Message;

pub(in crate::net::ws_bridge) struct Entry {
    pub(in crate::net::ws_bridge) generation: u64,
    pub(in crate::net::ws_bridge) window_label: String,
    pub(in crate::net::ws_bridge) host_id: Option<String>,
    pub(in crate::net::ws_bridge) tx: mpsc::UnboundedSender<Message>,
    pub(in crate::net::ws_bridge) _cancel: oneshot::Sender<()>,
}
