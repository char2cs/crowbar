use gpui::{BoxShadow, point, px};

use crate::foundation::design::theme::palette::Palette;

const OFFSET: f32 = 1.0;
const WIDTH: f32 = 2.0;

pub fn focus_ring(palette: &Palette) -> Vec<BoxShadow> {
    let layer = |color, spread| BoxShadow {
        color,
        offset: point(px(0.0), px(0.0)),
        blur_radius: px(0.0),
        spread_radius: px(spread),
        inset: false,
    };
    vec![
        layer(palette.ring(), OFFSET + WIDTH),
        layer(palette.background(), OFFSET),
    ]
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::foundation::design::theme::Theme;
    use crate::foundation::design::theme::color::surface::Surface;

    #[test]
    fn ring_is_two_pixels_beyond_a_one_pixel_offset() {
        let palette = Theme::default().palette(Surface::Window);
        let layers = focus_ring(&palette);
        let spreads: Vec<f32> = layers.iter().map(|l| l.spread_radius.into()).collect();
        assert_eq!(spreads, [3.0, 1.0]);
        assert_eq!(layers[0].color, palette.ring());
        assert_eq!(layers[1].color, palette.background());
    }
}
