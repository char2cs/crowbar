use protocol::{ExtensionId, HostId};

#[derive(Debug, Clone, PartialEq, Eq, Hash)]
pub enum Kind {
    Core,
    Extension {
        host: HostId,
        extension: ExtensionId,
        install: String,
    },
    Browser,
}
