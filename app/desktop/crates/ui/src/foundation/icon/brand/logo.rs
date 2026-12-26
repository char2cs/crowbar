use std::path::Path;
use std::sync::Arc;

use gpui::{
    App, Bounds, Corners, IntoElement, ObjectFit, Pixels, RenderOnce, Styled as _, Window, canvas,
    px,
};

use crate::foundation::icon::raster::raster_cache::{RasterCache, paint_exact};

const DEFAULT_SIZE: Pixels = px(16.0);

#[derive(Debug, Clone, IntoElement)]
pub struct Logo {
    path: Arc<Path>,
    size: Pixels,
    corner: Pixels,
}

impl Logo {
    #[must_use]
    pub fn new(path: impl AsRef<Path>) -> Self {
        Self {
            path: Arc::from(path.as_ref()),
            size: DEFAULT_SIZE,
            corner: Pixels::ZERO,
        }
    }

    #[must_use]
    pub fn size(
        mut self,
        size: Pixels,
    ) -> Self {
        self.size = size;
        self
    }

    #[must_use]
    pub fn rounded(
        mut self,
        corner: Pixels,
    ) -> Self {
        self.corner = corner;
        self
    }
}

fn paint(
    logo: Logo,
    bounds: Bounds<Pixels>,
    window: &mut Window,
    cx: &mut App,
) {
    let frame = bounds.size.to_device_pixels(window.scale_factor());
    if let Some(image) = RasterCache::logo(logo.path, frame, (window, cx)) {
        let corners = Corners::all(logo.corner);
        paint_exact((image, &ObjectFit::Cover), (bounds, corners), window);
    }
}

impl RenderOnce for Logo {
    fn render(
        self,
        _window: &mut Window,
        _cx: &mut App,
    ) -> impl IntoElement {
        let size = self.size;
        canvas(
            |_, _, _| (),
            move |bounds, (), window, cx| paint(self, bounds, window, cx),
        )
        .size(size)
        .flex_none()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{DevicePixels, TestAppContext, VisualTestContext, size};

    use super::*;
    use crate::testing::test_support::probe::open;

    const ICON: &str = concat!(
        env!("CARGO_MANIFEST_DIR"),
        "/../../../mobile/src-tauri/icons/32x32.png"
    );

    fn tiles(cx: &mut VisualTestContext) -> Vec<gpui::Size<DevicePixels>> {
        cx.update(|window, _| {
            let sprites = window.rendered_scene().polychrome_sprites.iter();
            sprites.map(|sprite| sprite.tile.bounds.size).collect()
        })
    }

    #[gpui::test]
    fn a_logo_is_redrawn_for_each_display_and_never_blanks_between(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| Logo::new(ICON).size(px(14.0)).rounded(px(5.0)));
        let low = size(DevicePixels(14), DevicePixels(14));
        let between = size(DevicePixels(21), DevicePixels(21));
        cx.simulate_scale_factor_change(1.0);
        cx.run_until_parked();
        assert_eq!(tiles(cx), [low]);
        cx.simulate_scale_factor_change(1.5);
        assert_eq!(tiles(cx), [low], "the last raster while the next loads");
        cx.run_until_parked();
        assert_eq!(tiles(cx), [between]);
    }

    #[gpui::test]
    fn a_missing_logo_keeps_its_box_and_draws_nothing(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| Logo::new("/nonexistent.png").size(px(20.0)));
        cx.run_until_parked();
        assert_eq!(tiles(cx), []);
        let side = cx.debug_bounds("probe").map(|bounds| bounds.size.height);
        assert_eq!(side, Some(px(20.0)));
    }
}
