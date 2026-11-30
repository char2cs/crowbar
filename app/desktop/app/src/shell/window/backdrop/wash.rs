use std::rc::Rc;
use std::sync::Arc;

use gpui::{Bounds, Corners, Pixels, RenderImage, Size, Window, point, size};
use gradient::{Backing, Conditions, Fill, Raster, SpaceTheme, base_tint};

use crate::shell::window::backdrop::pixels::{color_of, image_of, single_of};

type Shown = (Option<gradient::Rgba>, Rc<Fill>);
type Source = (Rc<Fill>, Size<Pixels>);
type Shape = (Rc<Fill>, u32);

const ROWS_PER_SHAPE: u32 = 8;

#[derive(Default)]
pub(super) struct Wash {
    shown: Option<Shown>,
    pub(super) raster: Option<(Shape, Arc<RenderImage>)>,
}

impl Wash {
    pub(super) fn show(
        &mut self,
        theme: &SpaceTheme,
        conditions: Conditions,
    ) -> bool {
        let see_through = conditions.backing() == Backing::Translucent;
        let base = see_through.then(|| base_tint(conditions.scheme()));
        let fill = gradient::fill(theme, conditions);
        let kept = self.shown.as_ref().filter(|(_, kept)| **kept == fill);
        let fill = kept.map_or_else(|| Rc::new(fill), |(_, kept)| Rc::clone(kept));
        let shown = Some((base, fill));
        let changed = shown != self.shown;
        self.shown = shown;
        changed
    }

    pub(super) fn paint_base(
        &self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        let base = self.shown.as_ref().and_then(|(base, _)| *base);
        if let Some(base) = base {
            window.paint_quad(gpui::fill(bounds, color_of(base)));
        }
    }

    pub(super) fn paint_fill(
        &mut self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        let Some((_, fill)) = self.shown.clone() else {
            return;
        };
        if let Fill::Solid(color) = *fill {
            self.discard(window);
            return window.paint_quad(gpui::fill(bounds, color_of(color)));
        }
        let Some(image) = self.image((fill, bounds.size), window) else {
            return;
        };
        let grown = grown(bounds, &image);
        let painted = window.paint_image(bounds, grown, Corners::default(), image, 0, false);
        if let Err(error) = painted {
            tracing::warn!(%error, "the space's gradient could not be painted");
        }
    }

    fn image(
        &mut self,
        (fill, area): Source,
        window: &mut Window,
    ) -> Option<Arc<RenderImage>> {
        let size = [area.width, area.height].map(f64::from);
        let shape = Raster::rows_for(size) / ROWS_PER_SHAPE;
        if let Some(((kept, drawn), image)) = &self.raster
            && Rc::ptr_eq(kept, &fill)
            && *drawn == shape
        {
            return Some(Arc::clone(image));
        }
        self.discard(window);
        let raster = Raster::of(&fill, size);
        let sides = [raster.width(), raster.height()];
        let image = image_of(sides, raster.into_bgra())?;
        self.raster = Some(((fill, shape), Arc::clone(&image)));
        Some(image)
    }

    fn discard(
        &mut self,
        window: &mut Window,
    ) {
        if let Some((_, image)) = self.raster.take()
            && let Err(error) = window.drop_image(image)
        {
            tracing::warn!(%error, "the old gradient stayed in the image atlas");
        }
    }
}

fn grown(
    bounds: Bounds<Pixels>,
    image: &RenderImage,
) -> Bounds<Pixels> {
    let texels = image.size(0).map(|side| single_of(u32::from(side)));
    let inner = texels.map(|side| side - 2.0 * single_of(Raster::BORDER));
    let texel = size(
        bounds.size.width / inner.width,
        bounds.size.height / inner.height,
    );
    Bounds {
        origin: bounds.origin - point(texel.width, texel.height),
        size: size(
            bounds.size.width + texel.width * 2.0,
            bounds.size.height + texel.height * 2.0,
        ),
    }
}

#[cfg(test)]
mod tests {
    use gpui::px;
    use gradient::Scheme;

    use super::*;

    type Shows = (Backing, bool);

    #[test]
    fn only_a_different_wash_is_a_change() {
        const SHOWS: &[Shows] = &[
            (Backing::Opaque, true),
            (Backing::Opaque, false),
            (Backing::Translucent, true),
        ];
        let mut wash = Wash::default();
        for &(backing, changed) in SHOWS {
            let conditions = Conditions::new(Scheme::Light, backing);
            let found = wash.show(&SpaceTheme::default(), conditions);
            assert_eq!(found, changed, "{backing:?}");
        }
    }

    #[test]
    fn the_border_texels_land_outside_the_bounds() {
        let image = image_of([4, 6], vec![0; 96]).expect("an image");
        let bounds = Bounds::new(point(px(0.0), px(0.0)), size(px(100.0), px(200.0)));
        let wanted = Bounds::new(point(px(-50.0), px(-50.0)), size(px(200.0), px(300.0)));
        assert_eq!(grown(bounds, &image), wanted);
    }
}
