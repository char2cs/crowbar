use gpui::{
    App, Bounds, Corners, Hsla, IntoElement, ObjectFit, Pixels, RenderOnce, Rgba, SharedString,
    Styled as _, Window, canvas, px,
};

use crate::foundation::icon::raster::raster_cache::{RasterCache, paint_exact};

const CURRENT_COLOR: &str = "currentColor";
const DEFAULT_SIZE: Pixels = px(16.0);
const CHANNEL: f32 = 255.0;

#[derive(Debug, Clone, IntoElement)]
pub struct ProviderGlyph {
    svg: SharedString,
    color: Hsla,
    size: Pixels,
}

impl ProviderGlyph {
    #[must_use]
    pub fn new(
        svg: impl Into<SharedString>,
        color: Hsla,
    ) -> Self {
        Self {
            svg: svg.into(),
            color,
            size: DEFAULT_SIZE,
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
}

pub(crate) fn paint_markup(
    markup: SharedString,
    bounds: Bounds<Pixels>,
    window: &mut Window,
    cx: &mut App,
) {
    let frame = bounds.size.to_device_pixels(window.scale_factor());
    if let Some(image) = RasterCache::artwork(markup, frame, (window, cx)) {
        let square = (bounds, Corners::default());
        paint_exact((image, &ObjectFit::Contain), square, window);
    }
}

impl RenderOnce for ProviderGlyph {
    fn render(
        self,
        _window: &mut Window,
        _cx: &mut App,
    ) -> impl IntoElement {
        let size = self.size;
        canvas(
            |_, _, _| (),
            move |bounds, (), window, cx| {
                let markup = inked(&self.svg, self.color);
                paint_markup(markup, bounds, window, cx);
            },
        )
        .size(size)
        .flex_none()
    }
}

pub(crate) fn inked(
    svg: &str,
    color: Hsla,
) -> SharedString {
    svg.replace(CURRENT_COLOR, &css_color(color)).into()
}

fn css_color(color: Hsla) -> String {
    let rgba = Rgba::from(color);
    let channel = |value: f32| (value * CHANNEL).round();
    format!(
        "rgba({},{},{},{})",
        channel(rgba.r),
        channel(rgba.g),
        channel(rgba.b),
        rgba.a
    )
}

#[cfg(test)]
mod tests {
    use gpui::{DevicePixels, TestAppContext, VisualTestContext, hsla, size};

    use super::*;
    use crate::testing::test_support::probe::open;

    const WIDE_VIEW: &str = r#"<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256"><path d="M32 32h192v192H32z"/></svg>"#;

    fn first_alpha(
        cx: &mut TestAppContext,
        markup: &str,
    ) -> Option<u8> {
        let drawn = cx.update(|cx| {
            let renderer = cx.svg_renderer();
            let parsed = renderer.parse_svg(markup.as_bytes()).expect("parses");
            renderer.render_parsed(&parsed, 0.5)
        });
        let drawn = drawn.expect("renders");
        drawn.as_bytes(0).and_then(|bytes| bytes.get(3).copied())
    }

    #[gpui::test]
    fn a_faded_part_of_a_faded_ink_keeps_both_fades(cx: &mut TestAppContext) {
        const FADED: &str = r#"<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 4" fill="currentColor"><path fill-opacity="0.15" d="M0 0h4v4H0z"/></svg>"#;
        let markup = inked(FADED, hsla(0.0, 0.0, 1.0, 0.8));
        let alpha = first_alpha(cx, &markup);
        assert!(matches!(alpha, Some(30..=31)), "{alpha:?}");
    }

    type Drawn = Vec<(gpui::Size<DevicePixels>, f32)>;

    fn drawn(cx: &mut VisualTestContext) -> Drawn {
        cx.update(|window, _| {
            let sprites = window.rendered_scene().polychrome_sprites.iter();
            sprites
                .map(|sprite| (sprite.tile.bounds.size, sprite.bounds.size.width.0))
                .collect()
        })
    }

    #[gpui::test]
    fn artwork_is_rasterized_at_exactly_the_pixels_it_covers(cx: &mut TestAppContext) {
        const CASES: [(f32, i32, f32); 3] = [(1.0, 14, 14.0), (2.0, 28, 28.0), (1.5, 21, 21.0)];
        let cx = open(cx, |_, _| {
            ProviderGlyph::new(WIDE_VIEW, hsla(0.0, 0.0, 1.0, 1.0)).size(px(14.0))
        });
        for (scale, side, covered) in CASES {
            cx.simulate_scale_factor_change(scale);
            cx.run_until_parked();
            let device = DevicePixels(side);
            let exact = [(size(device, device), covered)];
            assert_eq!(drawn(cx), exact, "scale {scale}");
        }
    }

    #[test]
    fn the_parts_drawn_in_the_current_colour_take_the_ink_and_the_rest_keep_theirs() {
        let svg = r##"<svg><path fill="currentColor"/><path fill="#d97757"/></svg>"##;
        let white = hsla(0.0, 0.0, 1.0, 1.0);
        assert_eq!(
            inked(svg, white).as_ref(),
            r##"<svg><path fill="rgba(255,255,255,1)"/><path fill="#d97757"/></svg>"##
        );
    }
}
