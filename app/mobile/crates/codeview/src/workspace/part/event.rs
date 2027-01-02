use panehost::HostEvent;
use protocol::PaneId;
use sheet::Request;
use stage::Page;
use store::extensions::{PageCall, SlotAction};

#[derive(Debug, Clone)]
pub enum Event {
    Became(String),
    Turn(Page),
    Ask(Box<Request>),
    OpenLink(String),
    OpenThread(String),
    PageCall(Box<PageCall>),
    Page(Box<HostEvent>),
    Command { pane: PaneId, command: String },
    Act { pane: PaneId, action: SlotAction },
    Changed,
    Shown,
}
