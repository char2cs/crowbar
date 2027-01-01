use std::sync::Arc;

use protocol::{ExtensionId, HostId};

use crate::catalog::{ExtensionBundles, Found, UiDigests};

struct Unrecorded {
    answer: Option<String>,
}

impl UiDigests for Unrecorded {
    fn digest(
        &self,
        _owner: (HostId, ExtensionId),
        found: Found,
    ) {
        found(Ok(self.answer.clone()));
    }
}

pub(crate) fn no_extension_bundles() -> ExtensionBundles {
    ExtensionBundles::new(Arc::new(Unrecorded { answer: None }))
}

pub(crate) fn recorded_extension_bundles() -> ExtensionBundles {
    ExtensionBundles::new(Arc::new(Unrecorded {
        answer: Some("d".to_owned()),
    }))
}
