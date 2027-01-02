mod grain;
mod layer;
mod pixels;
mod wash;

use gpui::{
    Bounds, Context, Corners, Div, Entity, IntoElement, ParentElement as _, Pixels, Render,
    Styled as _, Window, canvas, div,
};
use gradient::{Backing, Conditions, SpaceTheme};
use ui::Motion;

use crate::backdrop::layer::Layer;
pub(crate) use crate::backdrop::pixels::color_of;

const HALFWAY: f32 = 0.5;

type Select = fn(&mut Backdrop) -> &mut Layer;
type Shape = (Bounds<Pixels>, Corners<Pixels>);
type Paint = fn(&mut Layer, Shape, &mut Window);
type Weight = (f32, f32);

#[derive(Debug, Default)]
pub struct Backdrop {
    shown: Layer,
    incoming: Layer,
    blend: Option<(f32, Backing)>,
    corners: Corners<Pixels>,
}

impl Backdrop {
    pub fn show(
        &mut self,
        theme: &SpaceTheme,
        conditions: Conditions,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some((progress, _)) = self.blend.take() {
            return self.land((theme, conditions), progress, cx);
        }
        let clock = (cx.background_executor().now(), Motion::of(cx));
        if self.shown.show((theme, conditions), clock) {
            cx.notify();
        }
    }

    pub fn blend(
        &mut self,
        ends: &[SpaceTheme; 2],
        (progress, conditions): (f32, Conditions),
        cx: &mut Context<'_, Self>,
    ) {
        let [from, to] = ends;
        let left = self.shown.snap((from, conditions));
        let come = (progress, conditions.backing());
        let entering = self.incoming.snap((to, conditions));
        let moved = self.blend.replace(come) != Some(come);
        let changed = left || entering || moved;
        if changed {
            cx.notify();
        }
    }

    pub fn round(
        &mut self,
        corners: Corners<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.corners != corners {
            self.corners = corners;
            cx.notify();
        }
    }

    fn land(
        &mut self,
        look: (&SpaceTheme, Conditions),
        progress: f32,
        cx: &mut Context<'_, Self>,
    ) {
        if progress >= HALFWAY {
            std::mem::swap(&mut self.shown, &mut self.incoming);
        }
        self.shown.snap(look);
        cx.notify();
    }

    fn paint(
        &mut self,
        (select, paint): (Select, Paint),
        bounds: Bounds<Pixels>,
        window: &mut Window,
    ) {
        let shape = (bounds, self.corners);
        paint(select(self), shape, window);
    }

    fn front(&mut self) -> &mut Layer {
        &mut self.shown
    }

    fn back(&mut self) -> &mut Layer {
        &mut self.incoming
    }
}

fn weights((come, backing): (f32, Backing)) -> [Option<Weight>; 2] {
    let left = 1.0 - come;
    let below = match backing {
        Backing::Opaque => 1.0,
        Backing::Translucent => left,
    };
    [Some((below, left)), Some((come, come))]
}

fn sheet(
    backdrop: Entity<Backdrop>,
    layer: (Select, Paint),
) -> impl IntoElement {
    let paint = move |bounds, (), window: &mut Window, cx: &mut gpui::App| {
        backdrop.update(cx, |backdrop, _| backdrop.paint(layer, bounds, window));
    };
    canvas(|_, _, _| (), paint).absolute().inset_0()
}

fn faded(
    opacity: f32,
    sheet: impl IntoElement,
) -> Div {
    div().absolute().inset_0().opacity(opacity).child(sheet)
}

impl Backdrop {
    fn weigh_layers(
        &mut self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Vec<(Select, f32, f32)> {
        let clock = (cx.background_executor().now(), Motion::of(cx));
        let weights = self.blend.map_or([Some((1.0, 1.0)), None], weights);
        let selects: [Select; 2] = [Self::front, Self::back];
        let shown = selects.into_iter().zip(weights);
        let shown = shown.filter_map(|(select, weight)| Some((select, weight?)));
        let shown: Vec<(Select, Weight)> = shown.collect();
        let gliding =
            |&(select, _): &(Select, Weight)| select(self).grain.is_gliding(clock.0, clock.1);
        if shown.iter().any(gliding) {
            window.request_animation_frame();
        }
        let weighed = shown.into_iter().map(|(select, weight)| {
            let (fill, share) = weight;
            let grain = select(self).grain.opacity(clock.0, clock.1);
            (select, fill, grain * share)
        });
        weighed.collect()
    }
}

impl Render for Backdrop {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let layers = self.weigh_layers(window, cx);
        let entity = cx.entity();
        let fills = layers.iter().map(|&(select, weight, _)| {
            faded(weight, sheet(entity.clone(), (select, Layer::paint_fill)))
        });
        let grains =
            layers
                .iter()
                .filter(|(_, _, opacity)| *opacity > 0.0)
                .map(|&(select, _, opacity)| {
                    faded(opacity, sheet(entity.clone(), (select, Layer::paint_grain)))
                });
        div()
            .absolute()
            .inset_0()
            .children(fills.collect::<Vec<_>>())
            .children(grains.collect::<Vec<_>>())
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use gpui::{
        AppContext as _, Entity, RenderImage, Rgba, TestAppContext, VisualTestContext, px, size,
    };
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
        (SEE_THROUGH, &[]),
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
                .shown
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
    fn a_slide_blends_the_two_spaces(cx: &mut TestAppContext) {
        let (backdrop, window) = opened(cx);
        let red = stored(&[[242, 234, 228]]);
        let blue = stored(&[[228, 234, 242]]);
        show((&backdrop, window), &red, OPAQUE);
        let alone = visible_quads(window);
        backdrop.update(window, |backdrop, cx| {
            backdrop.blend(&[red.clone(), blue.clone()], (0.25, OPAQUE), cx);
        });
        window.run_until_parked();
        let both = visible_quads(window);
        let alphas: Vec<f32> = both.iter().map(|quad| quad.a).collect();
        assert_eq!(alphas, [1.0, 0.25], "nothing shines through: {both:?}");
        assert_eq!(both[0].r, alone[0].r, "the left space");
        assert!(both[1].b > both[1].r, "the entering space");
        show((&backdrop, window), &blue, OPAQUE);
        let landed = visible_quads(window);
        assert_eq!(landed.len(), 1, "{landed:?}");
        assert!((landed[0].a - 1.0).abs() < f32::EPSILON && landed[0].b > landed[0].r);
    }

    #[gpui::test]
    fn two_spaces_of_a_see_through_window_give_way_to_each_other(cx: &mut TestAppContext) {
        let (backdrop, window) = opened(cx);
        let red = stored(&[[242, 234, 228]]);
        show((&backdrop, window), &red, SEE_THROUGH);
        let alone = visible_quads(window)[0].a;
        backdrop.update(window, |backdrop, cx| {
            backdrop.blend(&[red.clone(), red.clone()], (0.25, SEE_THROUGH), cx);
        });
        window.run_until_parked();
        let both = visible_quads(window);
        let shares = [0.75, 0.25].map(|share| share * alone);
        let found: Vec<f32> = both.iter().map(|quad| quad.a).collect();
        let near = |(found, want): (&f32, f32)| (found - want).abs() < 0.001;
        assert!(found.iter().zip(shares).all(near), "{found:?} {shares:?}");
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
        let tiles = backdrop.read_with(window, |backdrop, _| backdrop.shown.grain.tiles.clone());
        let tile = tiles.first().and_then(|(_, image)| image.clone());
        let tile = tile.expect("a decoded tile");
        assert_eq!(tiles.len(), 1, "one tile for the window's scale");
        window.update(|window, _| {
            assert!(window.has_image_atlas_entry(&tile), "painted");
        });
    }
}
