use protocol::{DaemonRequest, DaemonTransport, RelayEndpoint, RelayScope, Responder};

#[derive(Debug)]
pub struct NoDaemon {
    answer: fn() -> protocol::Error,
    heard: Option<async_channel::Sender<String>>,
}

impl NoDaemon {
    pub fn timing_out() -> Self {
        Self {
            answer: || protocol::Error::Timeout,
            heard: None,
        }
    }

    pub fn telling(heard: async_channel::Sender<String>) -> Self {
        Self {
            heard: Some(heard),
            ..Self::timing_out()
        }
    }
}

impl DaemonTransport for NoDaemon {
    fn request(
        &self,
        request: DaemonRequest,
        respond: Responder,
    ) {
        if let Some(heard) = &self.heard {
            let line = format!(
                "{} {}",
                request.method().as_str(),
                request.target().as_str()
            );
            heard.try_send(line).unwrap_or_default();
        }
        respond(Err((self.answer)()));
    }

    fn relay_endpoint(
        &self,
        _scope: &RelayScope,
    ) -> protocol::Result<RelayEndpoint> {
        Err((self.answer)())
    }
}

#[cfg(test)]
mod tests {
    use protocol::{HostId, HttpMethod, PaneOrigin, RequestTarget};

    use super::*;

    #[test]
    fn a_daemon_that_is_not_there_tells_what_was_asked_and_times_out() {
        let (heard, lines) = async_channel::unbounded();
        let (answered, answers) = async_channel::unbounded();
        let target = RequestTarget::new("/v1/threads").unwrap();
        let request = DaemonRequest::new(
            HostId::new("h1").unwrap(),
            PaneOrigin::Core,
            HttpMethod::new("GET").unwrap(),
            target,
        );
        NoDaemon::telling(heard).request(
            request,
            Box::new(move |answer| answered.try_send(answer.is_err()).unwrap()),
        );
        assert_eq!(lines.try_recv().unwrap(), "GET /v1/threads");
        assert!(answers.try_recv().unwrap(), "it never answers");
    }
}
