use std::time::Duration;

pub(in crate::net::ws_bridge) struct OpenRequest {
    pub(in crate::net::ws_bridge) conn_id: String,
    pub(in crate::net::ws_bridge) path: String,
    pub(in crate::net::ws_bridge) host_id: Option<String>,
    pub(in crate::net::ws_bridge) window_label: String,
    pub(in crate::net::ws_bridge) read_idle_timeout: Option<Duration>,
}
