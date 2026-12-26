use std::path::Path;
use std::sync::Arc;

use gpui::{App, Asset, DevicePixels, ImageCacheError, RenderImage, Size};

use crate::foundation::icon::adapters::logo_bytes::logo_bytes;
use crate::foundation::icon::raster::rasterize::logo_raster;

#[derive(Debug)]
pub(crate) enum LogoFile {}

impl Asset for LogoFile {
    type Source = (Arc<Path>, Size<DevicePixels>);
    type Output = Result<Arc<RenderImage>, ImageCacheError>;

    fn load(
        (path, frame): Self::Source,
        cx: &mut App,
    ) -> impl Future<Output = Self::Output> + Send + 'static {
        let renderer = cx.svg_renderer();
        async move { logo_raster(&renderer, logo_bytes(&path)?, frame) }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{DevicePixels, TestAppContext, size};

    use super::*;

    #[gpui::test]
    fn a_logo_file_is_read_and_rasterized_off_the_first_frame(cx: &mut TestAppContext) {
        let png = concat!(
            env!("CARGO_MANIFEST_DIR"),
            "/../../../mobile/src-tauri/icons/32x32.png"
        );
        let frame = size(DevicePixels(14), DevicePixels(14));
        let source = (Arc::from(Path::new(png)), frame);
        let first = cx.update(|cx| cx.fetch_asset::<LogoFile>(&source));
        assert!(first.is_none(), "nothing is read on the UI thread");
        cx.run_until_parked();
        let loaded = cx.update(|cx| cx.fetch_asset::<LogoFile>(&source));
        let drawn = loaded.and_then(Result::ok).map(|image| image.size(0));
        assert_eq!(drawn, Some(frame));
    }
}
