use webview::ProtocolRequest;

use crate::scheme::origin_table::assignment::Assignment;
use crate::scheme::route::Route;

#[derive(Debug)]
pub(crate) struct Authorized {
    pub(crate) request: ProtocolRequest,
    pub(crate) assignment: Assignment,
    pub(crate) route: Route,
}
