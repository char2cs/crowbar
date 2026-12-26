mod end;
mod ends;

pub(crate) use end::End;
pub use ends::Ends;

use protocol::RelayScope;

#[derive(Debug, Clone)]
pub(crate) struct Attachment {
    pub(crate) scope: RelayScope,
    pub(crate) ends: Ends,
}
