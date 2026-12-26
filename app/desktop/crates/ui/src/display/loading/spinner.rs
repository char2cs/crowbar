use gpui::{
    AnimationExt, App, Bounds, Canvas, ElementId, Hsla, IntoElement, Pixels, RenderOnce, Styled,
    TransformationMatrix, Window, canvas,
};

use crate::foundation::CubicBezier;
use crate::foundation::IconName;
use crate::foundation::Motion;
use crate::foundation::Surface;
use crate::foundation::Theme;
use crate::foundation::design::tokens::space::spacing;
use crate::foundation::design::tokens::timing;
use crate::foundation::opaque_debug;

const OPACITY: f32 = 0.8;
const DEGREES: f32 = 360.0;
const CENTRE: &str = "128 128";
const CLOSE: &str = "</svg>";

#[derive(IntoElement)]
pub struct Spinner {
    id: ElementId,
    size: Pixels,
    surface: Surface,
    color: Option<Hsla>,
}

impl Spinner {
    pub fn new(id: impl Into<ElementId>) -> Self {
        Self {
            id: id.into(),
            size: spacing::STEP_4,
            surface: Surface::default(),
            color: None,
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
    pub fn on(
        mut self,
        surface: Surface,
    ) -> Self {
        self.surface = surface;
        self
    }

    #[must_use]
    pub fn color(
        mut self,
        color: Hsla,
    ) -> Self {
        self.color = Some(color);
        self
    }
}

fn degrees(delta: f32) -> f32 {
    (delta * DEGREES).round() % DEGREES
}

fn turned(
    artwork: &str,
    degrees: f32,
) -> Option<String> {
    let (root, body) = artwork.split_once('>')?;
    let (body, _) = body.rsplit_once(CLOSE)?;
    Some(format!(
        r#"{root}><g transform="rotate({degrees} {CENTRE})">{body}</g>{CLOSE}"#
    ))
}

fn paint(
    turn: (f32, Hsla),
    bounds: Bounds<Pixels>,
    window: &mut Window,
    cx: &mut App,
) {
    let (degrees, color) = turn;
    let artwork = std::str::from_utf8(IconName::CircleNotch.bytes());
    let Some(frame) = artwork.ok().and_then(|artwork| turned(artwork, degrees)) else {
        return;
    };
    let key = format!("spinner/{degrees}").into();
    let upright = TransformationMatrix::unit();
    let painted = window.paint_svg(bounds, key, Some(frame.as_bytes()), upright, color, cx);
    if let Err(error) = painted {
        tracing::warn!(%error, "a spinner could not be painted");
    }
}

fn ring(
    turn: (f32, Hsla),
    size: Pixels,
) -> Canvas<()> {
    canvas(
        |_, _, _| (),
        move |bounds, (), window, cx| paint(turn, bounds, window, cx),
    )
    .size(size)
    .flex_none()
}

impl RenderOnce for Spinner {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let muted = Theme::of(window, cx)
            .palette(self.surface)
            .muted_foreground()
            .opacity(OPACITY);
        let color = self.color.unwrap_or(muted);
        let size = self.size;
        ring((0.0, color), size).with_animation(
            self.id,
            Motion::essential_loop(timing::SPIN, CubicBezier::LINEAR),
            move |_, delta| ring((degrees(delta), color), size),
        )
    }
}

opaque_debug!(Spinner);

#[cfg(test)]
mod tests {
    use std::sync::Arc;
    use std::time::Duration;

    use gpui::{
        DevicePixels, MonochromeSprite, RenderImage, SvgSize, TestAppContext, TileId,
        TransformationMatrix, VisualTestContext, px, size,
    };

    use super::*;
    use crate::testing::test_support::probe::{measure, open};

    #[test]
    fn a_turn_is_whole_degrees_and_comes_back_to_the_start() {
        const CASES: [(f32, f32); 5] = [
            (0.0, 0.0),
            (0.25, 90.0),
            (0.5001, 180.0),
            (0.9999, 0.0),
            (1.0, 0.0),
        ];
        for (delta, turn) in CASES {
            assert_eq!(degrees(delta), turn, "{delta}");
        }
    }

    type Point = (usize, usize);
    type Gap = (f32, Point, Point);

    const FRAME: usize = 64;

    fn alpha_of(
        drawn: &RenderImage,
        (x, y): Point,
    ) -> Option<u8> {
        let at = (y * FRAME + x) * 4 + 3;
        drawn.as_bytes(0)?.get(at).copied()
    }

    fn ring_at(
        cx: &mut TestAppContext,
        turn: f32,
    ) -> Arc<RenderImage> {
        let artwork = std::str::from_utf8(IconName::CircleNotch.bytes()).expect("utf8");
        let svg = turned(artwork, turn).expect("turns");
        let svg = svg.replace("currentColor", "white");
        let frame = SvgSize::ExactSize(size(DevicePixels(64), DevicePixels(64)));
        let drawn = cx.update(|cx| {
            let renderer = cx.svg_renderer();
            let parsed = renderer.parse_svg(svg.as_bytes()).expect("parses");
            renderer.render_parsed(&parsed, frame)
        });
        drawn.expect("renders")
    }

    #[gpui::test]
    fn the_ring_turns_clockwise_so_its_gap_leads(cx: &mut TestAppContext) {
        const GAPS: [Gap; 4] = [
            (0.0, (32, 8), (56, 32)),
            (90.0, (56, 32), (32, 56)),
            (180.0, (32, 56), (8, 32)),
            (270.0, (8, 32), (32, 8)),
        ];
        for (turn, gap, ink) in GAPS {
            let drawn = ring_at(cx, turn);
            let seen = (alpha_of(&drawn, gap), alpha_of(&drawn, ink));
            assert_eq!(seen, (Some(0), Some(255)), "at {turn}");
        }
    }

    fn upright_tile(sprite: &MonochromeSprite) -> TileId {
        let unit = TransformationMatrix::unit();
        assert_eq!(sprite.transformation, unit, "never resampled at an angle");
        assert_eq!(sprite.bounds.size.width.0, 16.0, "sixteen pixels");
        let twice = size(DevicePixels(32), DevicePixels(32));
        assert_eq!(sprite.tile.bounds.size, twice, "two to one");
        sprite.tile.tile_id
    }

    fn redrawn(cx: &mut VisualTestContext) -> Vec<TileId> {
        cx.update(|window, cx| {
            window.refresh();
            window.draw(cx).clear(cx);
            let sprites = window.rendered_scene().monochrome_sprites.iter();
            sprites.map(upright_tile).collect()
        })
    }

    #[gpui::test]
    fn each_angle_is_rasterized_upright_at_twice_the_pixels_it_covers(cx: &mut TestAppContext) {
        const AT: [u64; 4] = [0, 125, 125, 333];
        let cx = open(cx, |_, _| Spinner::new("s"));
        cx.simulate_scale_factor_change(1.0);
        let mut seen = Vec::new();
        for millis in AT {
            cx.executor().advance_clock(Duration::from_millis(millis));
            let drawn = redrawn(cx);
            assert_eq!(drawn.len(), 1, "one ring at {millis}");
            seen.extend(drawn);
        }
        assert_ne!(seen.first(), seen.get(1), "the ring turned");
        assert_ne!(seen.get(2), seen.get(3), "and keeps turning");
    }

    #[gpui::test]
    fn default_size_is_sixteen_pixels(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| Spinner::new("s"));
        assert_eq!(
            (f32::from(bounds.size.width), f32::from(bounds.size.height)),
            (16.0, 16.0)
        );
        let big = measure(cx, |_, _| Spinner::new("s").size(px(24.0)));
        assert_eq!(f32::from(big.size.width), 24.0);
    }

    #[gpui::test]
    fn an_explicit_colour_does_not_change_the_size(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| {
            Spinner::new("s").color(gpui::hsla(0.0, 0.0, 1.0, 1.0))
        });
        assert_eq!(f32::from(bounds.size.width), 16.0);
    }
}
