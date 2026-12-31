use std::sync::Arc;

use http::StatusCode;
use protocol::HostId;
use tokio_util::sync::CancellationToken;

use crate::error::Error;
use crate::transport::remote::link::host_link::HostLink;
use crate::transport::remote::link::host_links::HostLinks;
use crate::transport::remote::link::standing::Standing;

pub(crate) struct Attempt {
    links: Arc<HostLinks>,
    host: HostId,
    era: CancellationToken,
    since: Standing,
}

impl Attempt {
    pub(crate) fn start(
        links: Arc<HostLinks>,
        host: HostId,
        era: CancellationToken,
    ) -> Self {
        let since = links.standing(&host);
        Self {
            links,
            host,
            era,
            since,
        }
    }

    pub(crate) fn era(&self) -> &CancellationToken {
        &self.era
    }

    pub(crate) fn answered(
        &mut self,
        status: StatusCode,
    ) {
        self.since = self.links.answered(&self.host, HostLink::answering(status));
    }

    pub(crate) fn failed(
        &self,
        error: &Error,
    ) {
        if let Some(link) = HostLink::failing(error) {
            self.links.failed(&self.host, self.since, link);
        }
    }

    pub(crate) fn lost(&self) {
        self.links.lost(&self.host, self.since);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::hosts::{Endpoint, HostRegistry};

    fn host() -> HostId {
        HostId::new("host-1").unwrap()
    }

    fn known() -> HostLinks {
        let registry = Arc::new(HostRegistry::in_memory());
        let endpoint = Endpoint::parse("a.local:1").unwrap();
        registry.insert_blocking(host(), endpoint).unwrap();
        HostLinks::new(registry)
    }

    fn attempt(links: &Arc<HostLinks>) -> Attempt {
        Attempt::start(Arc::clone(links), host(), CancellationToken::new())
    }

    fn link(links: &HostLinks) -> Option<HostLink> {
        links.standing(&host()).link
    }

    #[test]
    fn a_stream_that_was_answered_and_then_lost_is_reconnecting() {
        let links = Arc::new(known());
        let mut stream = attempt(&links);
        stream.answered(StatusCode::SWITCHING_PROTOCOLS);
        assert_eq!(link(&links), Some(HostLink::Connected));
        stream.lost();
        assert_eq!(link(&links), Some(HostLink::Reconnecting));
    }

    #[test]
    fn a_host_that_is_not_known_has_no_link() {
        let links = Arc::new(known());
        attempt(&links).failed(&Error::UnknownHost(host()));
        assert_eq!(link(&links), None);
    }
}
