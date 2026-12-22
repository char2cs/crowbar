use crate::pane_host::catalog::pages::asset::bundle_asset::BundleAsset;

pub trait BundleSource: Send + Sync + 'static {
    fn read(
        &self,
        path: &str,
    ) -> Option<BundleAsset>;
}
