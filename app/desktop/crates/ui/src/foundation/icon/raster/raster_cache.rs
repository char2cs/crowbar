use std::collections::HashMap;
use std::path::Path;
use std::sync::Arc;

use gpui::{
    App, AssetLogger, Bounds, Corners, DevicePixels, Global, ImageCacheError, ObjectFit, Pixels,
    RenderImage, SharedString, Size, Window,
};

use crate::foundation::icon::brand::logo_file::LogoFile;
use crate::foundation::icon::raster::rasterize::svg_raster;

const KEPT: usize = 1024;

type Key = (SharedString, Size<DevicePixels>);
type Drawn = Option<Arc<RenderImage>>;

#[derive(Default)]
pub(crate) struct RasterCache {
    uses: u64,
    artwork: HashMap<Key, (u64, Drawn)>,
    logos: HashMap<Arc<Path>, Arc<RenderImage>>,
}

impl Global for RasterCache {}

impl RasterCache {
    pub(crate) fn artwork(
        svg: SharedString,
        frame: Size<DevicePixels>,
        (window, cx): (&mut Window, &mut App),
    ) -> Drawn {
        let key = (svg, frame);
        if let Some(kept) = cx.default_global::<Self>().used(&key) {
            return kept;
        }
        let contained = (frame, &ObjectFit::Contain);
        let image = logged(svg_raster(&cx.svg_renderer(), key.0.as_bytes(), contained));
        if let Some(evicted) = cx.default_global::<Self>().keep(key, image.clone()) {
            cx.drop_image(evicted, Some(window));
        }
        image
    }

    pub(crate) fn logo(
        path: Arc<Path>,
        frame: Size<DevicePixels>,
        (window, cx): (&mut Window, &mut App),
    ) -> Drawn {
        let source = (path, frame);
        let Some(loaded) = window.use_asset::<AssetLogger<LogoFile>>(&source, cx) else {
            return cx.default_global::<Self>().logos.get(&source.0).cloned();
        };
        let image = loaded.ok()?;
        let logos = &mut cx.default_global::<Self>().logos;
        logos.insert(source.0, Arc::clone(&image));
        Some(image)
    }

    fn used(
        &mut self,
        key: &Key,
    ) -> Option<Drawn> {
        self.uses += 1;
        let (last, drawn) = self.artwork.get_mut(key)?;
        *last = self.uses;
        Some(drawn.clone())
    }

    fn keep(
        &mut self,
        key: Key,
        drawn: Drawn,
    ) -> Drawn {
        self.artwork.insert(key, (self.uses, drawn));
        if self.artwork.len() <= KEPT {
            return None;
        }
        let stalest = self.artwork.iter().min_by_key(|(_, (last, _))| *last);
        let stalest = stalest.map(|(key, _)| key.clone())?;
        self.artwork.remove(&stalest).and_then(|(_, drawn)| drawn)
    }
}

fn logged(raster: Result<Arc<RenderImage>, ImageCacheError>) -> Drawn {
    raster
        .inspect_err(|error| tracing::warn!(%error, "artwork could not be rasterized"))
        .ok()
}

pub(crate) fn paint_exact(
    drawing: (Arc<RenderImage>, &ObjectFit),
    placing: (Bounds<Pixels>, Corners<Pixels>),
    window: &mut Window,
) {
    let (image, fit) = drawing;
    let (bounds, corners) = placing;
    let scale = window.scale_factor();
    let frame = Bounds {
        origin: window.pixel_snap_point(bounds.origin),
        size: bounds.size.to_device_pixels(scale).to_pixels(scale),
    };
    let placed = fit.get_bounds(frame, image.size(0));
    if let Err(error) = window.paint_image(frame, placed, corners, image, 0, false) {
        tracing::warn!(%error, "an image could not be painted");
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, size};

    use super::*;

    fn mark(width: usize) -> SharedString {
        format!(
            r#"<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h{width}v3H0z"/></svg>"#
        )
        .into()
    }

    fn is_held(
        old: &Drawn,
        new: Drawn,
    ) -> bool {
        let pair = old.as_ref().zip(new);
        pair.is_some_and(|(old, new)| Arc::ptr_eq(old, &new))
    }

    fn fill_then_overflow(
        window: &mut Window,
        cx: &mut App,
    ) {
        let frame = size(DevicePixels(4), DevicePixels(4));
        let mut draw = |width| RasterCache::artwork(mark(width), frame, (window, cx));
        let (first, second) = (draw(0), draw(1));
        (2..KEPT).for_each(|width| drop(draw(width)));
        assert!(is_held(&first, draw(0)), "drawn once and kept");
        draw(KEPT);
        assert!(is_held(&first, draw(0)), "the one just used stays");
        assert!(!is_held(&second, draw(1)), "the stalest was dropped");
    }

    #[gpui::test]
    fn artwork_is_ready_at_once_and_the_stalest_makes_room(cx: &mut TestAppContext) {
        let cx = cx.add_empty_window();
        cx.update(fill_then_overflow);
    }

    fn each_size(
        window: &mut Window,
        cx: &mut App,
    ) {
        for side in [14, 28] {
            let frame = size(DevicePixels(side), DevicePixels(side));
            let drawn = RasterCache::artwork(mark(8), frame, (window, cx));
            assert_eq!(drawn.map(|image| image.size(0)), Some(frame));
        }
    }

    #[gpui::test]
    fn each_size_is_its_own_raster(cx: &mut TestAppContext) {
        let cx = cx.add_empty_window();
        cx.update(each_size);
    }
}
