use protocol::{ExtensionId, HostId};

pub type Found = Box<dyn FnOnce(protocol::Result<Option<String>>) + Send + 'static>;

pub trait UiDigests: Send + Sync {
    fn digest(
        &self,
        owner: (HostId, ExtensionId),
        found: Found,
    );
}
