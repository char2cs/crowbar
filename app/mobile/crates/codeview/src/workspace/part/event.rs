use panehost::HostEvent;
use protocol::PaneId;
use sheet::Request;
use stage::Page;
use store::extensions::PageCall;

#[derive(Debug, Clone)]
pub enum Event {
    Turn(Page),
    Ask(Box<Request>),
    OpenLink(String),
    PageCall(Box<PageCall>),
    Page(Box<HostEvent>),
    Command { pane: PaneId, command: String },
    Changed,
}
