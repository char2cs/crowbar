use std::sync::Arc;

use protocol::{
    DaemonRequest, DaemonResponse, DaemonTransport, ExtensionId, HostId, RelayEndpoint, RelayScope,
    Responder,
};
use sha2::{Digest, Sha256};

use crate::catalog::{Found, UiDigests};
use crate::test_support::display::bundle_frames::FILES;
use crate::test_support::double::recording_transport::Recording;

const BUNDLES: [&str; 2] = ["/v1/ext/git/ui/", "/v1/ext/draw/ui/"];

pub(crate) struct BundleDaemon(pub(crate) Arc<Recording>);

fn file_asked(request: &DaemonRequest) -> Option<&'static str> {
    if request.method().as_str() != "GET" {
        return None;
    }
    let target = request.target().as_str();
    let path = BUNDLES
        .iter()
        .find_map(|bundle| target.strip_prefix(bundle))?;
    let (_, body) = FILES.iter().find(|(name, _)| *name == path)?;
    Some(body)
}

impl DaemonTransport for BundleDaemon {
    fn request(
        &self,
        request: DaemonRequest,
        respond: Responder,
    ) {
        let Some(body) = file_asked(&request) else {
            return self.0.request(request, respond);
        };
        let etag = format!("\"{:x}\"", Sha256::digest(body));
        let headers = vec![("etag".to_owned(), etag)];
        respond(Ok(DaemonResponse::new(
            200,
            headers,
            body.as_bytes().to_vec(),
        )));
    }

    fn relay_endpoint(
        &self,
        scope: &RelayScope,
    ) -> protocol::Result<RelayEndpoint> {
        self.0.relay_endpoint(scope)
    }
}

pub(crate) struct Digests;

impl UiDigests for Digests {
    fn digest(
        &self,
        _owner: (HostId, ExtensionId),
        found: Found,
    ) {
        found(Ok(Some("d".to_owned())));
    }
}
