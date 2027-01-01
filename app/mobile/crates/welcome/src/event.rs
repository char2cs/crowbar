use platform::KeyboardKind;
use protocol::HostId;
use sheet::Request;

#[derive(Debug, Clone, PartialEq)]
pub enum Event {
    Show(Request),
    Keyboard(KeyboardKind),
    Paired { host: HostId, client: String },
    Open { host: HostId, space: String },
    Closed,
}
