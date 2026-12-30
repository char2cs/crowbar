use gpui::{
    App, Hsla, IntoElement, Pixels, RenderOnce, Rgba, Styled as _, Window, canvas, px, rgb,
};

use crate::foundation::design::theme::Appearance;
use crate::foundation::design::theme::Surface;
use crate::foundation::design::theme::Theme;
use crate::foundation::icon::brand::provider_glyph::{inked, paint_markup};

const ASPECT_WIDTH_OVER_HEIGHT: f32 = 453.0 / 115.0;
const MOSS: u32 = 0x0060_6c38;
const DARK_MOSS_SHARE: f32 = 0.6;
const ARTWORK: &str = include_str!("../../../../assets/brand/crowbar-wordmark.svg");

#[derive(Debug, IntoElement)]
pub struct Wordmark {
    width: Pixels,
    color: Option<Hsla>,
}

impl Wordmark {
    #[must_use]
    pub fn new(width: Pixels) -> Self {
        Self { width, color: None }
    }

    #[must_use]
    pub fn moss(appearance: Appearance) -> Hsla {
        let moss = rgb(MOSS);
        if appearance == Appearance::Light {
            return moss.into();
        }
        let whitened = |channel: f32| channel * DARK_MOSS_SHARE + (1.0 - DARK_MOSS_SHARE);
        Rgba {
            r: whitened(moss.r),
            g: whitened(moss.g),
            b: whitened(moss.b),
            a: moss.a,
        }
        .into()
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

impl RenderOnce for Wordmark {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let muted = Theme::of(window, cx)
            .palette(Surface::Window)
            .muted_foreground();
        let color = self.color.unwrap_or(muted);
        canvas(
            |_, _, _| (),
            move |bounds, (), window, cx| {
                paint_markup(inked(ARTWORK, color), bounds, window, cx);
            },
        )
        .w(self.width)
        .h(px(f32::from(self.width) / ASPECT_WIDTH_OVER_HEIGHT))
        .flex_none()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{PolychromeSprite, TestAppContext, VisualTestContext, white};

    use super::*;
    use crate::testing::test_support::probe::open;

    fn is_one_to_one(sprite: &PolychromeSprite) -> bool {
        let shown = sprite.bounds.size;
        let stored = sprite.tile.bounds.size;
        let same =
            |shown: f32, stored: i32| (f64::from(shown) - f64::from(stored)).abs() < f64::EPSILON;
        same(shown.width.0, stored.width.0) && same(shown.height.0, stored.height.0)
    }

    fn exactness(cx: &mut VisualTestContext) -> Vec<bool> {
        cx.update(|window, _| {
            let sprites = window.rendered_scene().polychrome_sprites.iter();
            sprites.map(is_one_to_one).collect()
        })
    }

    #[gpui::test]
    fn the_logo_is_rasterized_at_the_pixels_it_covers(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| Wordmark::new(px(220.0)).color(white()));
        for scale in [1.0, 2.0] {
            cx.simulate_scale_factor_change(scale);
            cx.run_until_parked();
            assert_eq!(exactness(cx), [true], "one texel to one pixel at {scale}");
        }
    }

    #[test]
    fn the_logo_is_moss_and_paler_in_the_dark() {
        const CASES: [(Appearance, [f32; 3]); 2] = [
            (Appearance::Light, [96.0, 108.0, 56.0]),
            (Appearance::Dark, [159.6, 166.8, 135.6]),
        ];
        for (appearance, bytes) in CASES {
            let color = Rgba::from(Wordmark::moss(appearance));
            let mut channels = [color.r, color.g, color.b].into_iter().zip(bytes);
            let is_close = channels.all(|(channel, byte)| (channel * 255.0 - byte).abs() < 1.0);
            assert!(is_close, "{appearance:?}: {color:?}");
        }
    }

    #[test]
    fn the_logo_keeps_the_artwork_proportions() {
        let logo = Wordmark::new(px(453.0));
        assert!((f32::from(logo.width) / ASPECT_WIDTH_OVER_HEIGHT - 115.0).abs() < 0.01);
    }
}
