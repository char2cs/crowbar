use crate::pane_host::catalog::{BundleAsset, BundleSource};

pub(crate) struct Files {
    pub(crate) page: &'static str,
}

impl BundleSource for Files {
    fn read(
        &self,
        path: &str,
    ) -> Option<BundleAsset> {
        (path == self.page).then(|| BundleAsset {
            mime: "text/html",
            bytes: b"<p>".to_vec(),
        })
    }
}
