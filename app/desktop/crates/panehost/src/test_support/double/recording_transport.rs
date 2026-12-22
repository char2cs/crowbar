use std::sync::Mutex;

use protocol::{
    DaemonRequest, DaemonResponse, DaemonTransport, Error as TransportError, RelayEndpoint,
    RelayScope,
};

pub(crate) struct Recording {
    pub(crate) seen: Mutex<Vec<DaemonRequest>>,
    pub(crate) answer: Mutex<Option<protocol::Result<DaemonResponse>>>,
}

impl DaemonTransport for Recording {
    fn request(
        &self,
        request: DaemonRequest,
        respond: protocol::Responder,
    ) {
        self.seen.lock().unwrap().push(request);
        let answer = self.answer.lock().unwrap().take();
        respond(answer.unwrap_or(Err(TransportError::Timeout)));
    }

    fn relay_endpoint(
        &self,
        scope: &RelayScope,
    ) -> protocol::Result<RelayEndpoint> {
        Ok(RelayEndpoint::new(
            format!("ws://127.0.0.1:1/{}", scope.pane()),
            "token",
        ))
    }
}
