mod holder;
pub(crate) mod inbox;
mod spawn;

pub(crate) use holder::id::Id;
pub(crate) use holder::pool::Pool;
pub(crate) use inbox::{
    Gate, HostReport, MAX_MESSAGE_BYTES, Origin, first_url, is_browser, is_focus_frame, parse_hover,
};
pub use inbox::{HostEvent, Inbound, IpcMessage};
pub use spawn::config::Config;
pub(crate) use spawn::factory::Factory;
pub(crate) use spawn::request::{BLANK_URL, Request};

use crate::pane_host::slot::holder::owner::Owner;

#[derive(Debug)]
pub(crate) struct Slot {
    pub(crate) id: Id,
    pub(crate) kind: webview::Kind,
    pub(crate) parent: webview::ParentWindow,
    pub(crate) handle: webview::Handle,
    pub(crate) owner: Owner,
    pub(crate) follows_height: bool,
}
