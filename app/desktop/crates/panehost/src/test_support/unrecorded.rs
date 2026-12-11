use std::sync::Arc;

use protocol::{ExtensionId, HostId};

use crate::catalog::{ExtensionBundles, Found, UiDigests};

struct Unrecorded;

impl UiDigests for Unrecorded {
    fn digest(
        &self,
        _owner: (HostId, ExtensionId),
        found: Found,
    ) {
        found(None);
    }
}

pub(crate) fn no_extension_bundles() -> ExtensionBundles {
    ExtensionBundles::new(Arc::new(Unrecorded))
}
