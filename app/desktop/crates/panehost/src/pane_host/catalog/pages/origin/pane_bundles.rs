use std::sync::Arc;

use crate::pane_host::catalog::pages::asset::bundle_source::BundleSource;
use crate::pane_host::catalog::pages::origin::extension_bundles::ExtensionBundles;

#[derive(Clone)]
pub struct PaneBundles {
    pub core: Arc<dyn BundleSource>,
    pub extensions: ExtensionBundles,
}

impl std::fmt::Debug for PaneBundles {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("PaneBundles").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::pane_host::catalog::pages::asset::bundle_asset::BundleAsset;

    struct Core;

    impl BundleSource for Core {
        fn read(
            &self,
            _path: &str,
        ) -> Option<BundleAsset> {
            None
        }
    }

    #[test]
    fn debug_names_the_type_and_nothing_else() {
        let bundles = PaneBundles {
            core: Arc::new(Core),
            extensions: crate::test_support::no_extension_bundles(),
        };
        assert_eq!(format!("{bundles:?}"), "PaneBundles { .. }", "opaque");
    }
}
