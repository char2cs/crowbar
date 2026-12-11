use protocol::{ExtensionId, HostId};

pub type Found = Box<dyn FnOnce(Option<String>) + Send + 'static>;

pub trait UiDigests: Send + Sync {
    fn digest(
        &self,
        owner: (HostId, ExtensionId),
        found: Found,
    );
}

pub(crate) struct NoDigests;

impl UiDigests for NoDigests {
    fn digest(
        &self,
        _owner: (HostId, ExtensionId),
        found: Found,
    ) {
        found(None);
    }
}
