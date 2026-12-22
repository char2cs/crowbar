use webview::ProtocolRequest;

use crate::scheme::guard::assignment::Assignment;
use crate::scheme::protocol::route::Route;

#[derive(Debug)]
pub(crate) struct Authorized {
    pub(crate) request: ProtocolRequest,
    pub(crate) assignment: Assignment,
    pub(crate) route: Route,
}
