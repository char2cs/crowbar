mod grain;
mod wash;

use std::sync::Arc;

use gpui::{
    Bounds, Context, Entity, IntoElement, ParentElement as _, Pixels, Render, RenderImage, Rgba,
    Styled as _, Window, canvas, div,
};
use gradient::{Conditions, SpaceTheme};
use ui::Motion;

use crate::panes::content::single_precision::single_precision;

const BYTE: f64 = 255.0;

#[derive(Default)]
pub(crate) struct Backdrop {
    wash: wash::Wash,
    grain: grain::Grain,
}

impl Backdrop {
    pub(crate) fn show(
        &mut self,
        theme: &SpaceTheme,
        conditions: Conditions,
        cx: &mut Context<'_, Self>,
    ) {
        let now = cx.background_executor().now();
        let washed = self.wash.show(theme, conditions);
        let grained = self.grain.show(theme.texture(), (now, Motion::of(cx)));
        if washed || grained {
            cx.notify();
        }
    }

    fn paint_wash(
        &mut self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        self.wash.paint(bounds, window);
    }

    fn paint_grain(
        &mut self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        self.grain.paint(bounds, window);
    }
}

pub(crate) fn color_of(color: gradient::Rgba) -> Rgba {
    let [r, g, b] = color
        .channels()
        .map(|channel| single_precision(channel / BYTE));
    Rgba {
        r,
        g,
        b,
        a: single_precision(color.alpha()),
    }
}

fn single_of(count: u32) -> f32 {
    f32::from(u16::try_from(count).unwrap_or(u16::MAX))
}

fn image_of(
    [width, height]: [u32; 2],
    bgra: Vec<u8>,
) -> Option<Arc<RenderImage>> {
    let pixels = image::RgbaImage::from_raw(width, height, bgra)?;
    Some(Arc::new(RenderImage::new([image::Frame::new(pixels)])))
}

fn sheet(
    backdrop: Entity<Backdrop>,
    paint: fn(&mut Backdrop, Bounds<Pixels>, &mut Window),
) -> impl IntoElement {
    let paint = move |bounds, (), window: &mut Window, cx: &mut gpui::App| {
        backdrop.update(cx, |backdrop, _| paint(backdrop, bounds, window));
    };
    canvas(|_, _, _| (), paint).absolute().inset_0()
}

impl Render for Backdrop {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let (now, motion) = (cx.background_executor().now(), Motion::of(cx));
        if self.grain.is_gliding(now, motion) {
            window.request_animation_frame();
        }
        let opacity = self.grain.opacity(now, motion);
        let wash = sheet(cx.entity(), Backdrop::paint_wash);
        let grain = (opacity > 0.0).then(|| {
            let tiles = sheet(cx.entity(), Backdrop::paint_grain);
            div().absolute().inset_0().opacity(opacity).child(tiles)
        });
        div().absolute().inset_0().child(wash).children(grain)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, Entity, Rgba, TestAppContext, VisualTestContext, px, size};
    use gradient::{Backing, Scheme};
    use serde_json::json;

    use super::*;

    struct Host(Entity<Backdrop>);

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().size_full().relative().child(self.0.clone())
        }
    }

    const OPAQUE: Conditions = Conditions::new(Scheme::Light, Backing::Opaque);
    const SEE_THROUGH: Conditions = Conditions::new(Scheme::Light, Backing::Translucent);
    const BYTE: f32 = 255.0;

    type Quads = &'static [[f32; 4]];

    const DEFAULTS: &[(Conditions, Quads)] = &[
        (OPAQUE, &[[233.0, 233.0, 233.0, 255.0]]),
        (SEE_THROUGH, &[[236.0, 236.0, 234.0, 184.0]]),
    ];

    fn opened(cx: &mut TestAppContext) -> (Entity<Backdrop>, &mut VisualTestContext) {
        let backdrop = cx.new(|_| Backdrop::default());
        let shown = backdrop.clone();
        let (_, window) = cx.add_window_view(|_, _| Host(shown));
        (backdrop, window)
    }

    fn show(
        (backdrop, window): (&Entity<Backdrop>, &mut VisualTestContext),
        theme: &SpaceTheme,
        conditions: Conditions,
    ) {
        backdrop.update(window, |backdrop, cx| backdrop.show(theme, conditions, cx));
        window.run_until_parked();
    }

    fn stored(colors: &[[u8; 3]]) -> SpaceTheme {
        let dot = |color: &[u8; 3]| json!({"at": {"x": 100.0, "y": 100.0}, "color": color});
        let dots: Vec<_> = colors.iter().map(dot).collect();
        let theme = json!({"field": {"dots": dots}, "opacity": 0.5});
        serde_json::from_value(theme).expect("a stored theme")
    }

    fn visible_quads(window: &mut VisualTestContext) -> Vec<Rgba> {
        window.update(|window, _| {
            let quads = window.painted_quads().into_iter();
            let fills = quads.filter_map(|quad| quad.background.as_solid());
            let seen = fills.filter(|fill| fill.a > 0.0);
            seen.map(Rgba::from).collect()
        })
    }

    fn matches(
        found: &[Rgba],
        wanted: Quads,
    ) -> bool {
        let near = |(found, wanted): (&Rgba, &[f32; 4])| {
            let channels = [found.r, found.g, found.b, found.a];
            let mut pairs = channels.iter().zip(wanted);
            pairs.all(|(found, wanted)| (found * BYTE - wanted).abs() < 0.6)
        };
        found.len() == wanted.len() && found.iter().zip(wanted).all(near)
    }

    fn rastered(
        backdrop: &Entity<Backdrop>,
        window: &VisualTestContext,
    ) -> Arc<RenderImage> {
        let image = backdrop.read_with(window, |backdrop, _| {
            backdrop
                .wash
                .raster
                .as_ref()
                .map(|(_, image)| Arc::clone(image))
        });
        image.expect("a rasterised gradient")
    }

    #[gpui::test]
    fn a_space_without_a_theme_paints_the_default(cx: &mut TestAppContext) {
        let (backdrop, window) = opened(cx);
        for &(conditions, wanted) in DEFAULTS {
            show((&backdrop, window), &SpaceTheme::default(), conditions);
            let found = visible_quads(window);
            assert!(matches(&found, wanted), "{conditions:?}: {found:?}");
        }
    }

    #[gpui::test]
    fn a_one_colour_theme_paints_its_stop_colour(cx: &mut TestAppContext) {
        const STOP: Quads = &[[251.0, 248.0, 246.0, 255.0]];
        let (backdrop, window) = opened(cx);
        show((&backdrop, window), &stored(&[[242, 234, 228]]), OPAQUE);
        let found = visible_quads(window);
        assert!(matches(&found, STOP), "{found:?}");
    }

    #[gpui::test]
    fn a_replaced_gradient_leaves_the_image_atlas(cx: &mut TestAppContext) {
        let (backdrop, window) = opened(cx);
        let first = stored(&[[255, 0, 0], [0, 0, 255]]);
        show((&backdrop, window), &first, OPAQUE);
        let replaced = rastered(&backdrop, window);
        window.update(|window, _| {
            assert!(window.has_image_atlas_entry(&replaced), "painted");
        });
        show((&backdrop, window), &first, OPAQUE);
        assert_eq!(
            rastered(&backdrop, window),
            replaced,
            "kept while unchanged"
        );
        let second = stored(&[[0, 255, 0], [0, 0, 255]]);
        show((&backdrop, window), &second, OPAQUE);
        let shown = rastered(&backdrop, window);
        window.update(|window, _| {
            assert!(!window.has_image_atlas_entry(&replaced), "dropped");
            assert!(window.has_image_atlas_entry(&shown), "the new one");
        });
        show((&backdrop, window), &SpaceTheme::default(), OPAQUE);
        window.update(|window, _| {
            assert!(
                !window.has_image_atlas_entry(&shown),
                "a flat fill keeps none"
            );
        });
    }

    #[gpui::test]
    fn a_resize_reuses_the_gradient_until_its_aspect_moves(cx: &mut TestAppContext) {
        let (backdrop, window) = opened(cx);
        let theme = stored(&[[255, 0, 0], [0, 0, 255]]);
        window.simulate_resize(size(px(1024.0), px(640.0)));
        show((&backdrop, window), &theme, OPAQUE);
        let first = rastered(&backdrop, window);
        window.simulate_resize(size(px(1032.0), px(644.0)));
        window.run_until_parked();
        assert_eq!(rastered(&backdrop, window), first, "stretched");
        window.simulate_resize(size(px(1024.0), px(1280.0)));
        window.run_until_parked();
        assert_ne!(rastered(&backdrop, window), first, "drawn again");
    }

    #[gpui::test]
    fn a_textured_theme_repeats_its_tile_over_the_window(cx: &mut TestAppContext) {
        let (backdrop, window) = opened(cx);
        let mut theme = SpaceTheme::default();
        theme.texture_mut().turn_to(1.0, 0.0);
        show((&backdrop, window), &theme, OPAQUE);
        let tiles = backdrop.read_with(window, |backdrop, _| backdrop.grain.tiles.clone());
        let tile = tiles.first().and_then(|(_, image)| image.clone());
        let tile = tile.expect("a decoded tile");
        assert_eq!(tiles.len(), 1, "one tile for the window's scale");
        window.update(|window, _| {
            assert!(window.has_image_atlas_entry(&tile), "painted");
        });
    }
}
