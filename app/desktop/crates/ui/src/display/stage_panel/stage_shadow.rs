use gpui::{BoxShadow, Hsla, point, px, rgba};

use crate::foundation::Palette;

const PANEL_SHADE: u32 = 0x0000_008c;
const HEADER_SHADE: u32 = 0x0000_0066;
const PANEL_DROP: (f32, f32, f32) = (30.0, 90.0, -20.0);
const HAIRLINE_AROUND: (f32, f32, f32) = (0.0, 0.0, 1.0);
const HAIRLINE_UNDER: (f32, f32, f32) = (1.0, 0.0, 0.0);
const HEADER_DROP: (f32, f32, f32) = (12.0, 40.0, -24.0);

fn shadow(
    color: Hsla,
    (y, blur, spread): (f32, f32, f32),
) -> BoxShadow {
    BoxShadow {
        color,
        offset: point(px(0.0), px(y)),
        blur_radius: px(blur),
        spread_radius: px(spread),
        inset: false,
    }
}

pub(super) fn panel_shadow(palette: &Palette) -> Vec<BoxShadow> {
    vec![
        shadow(rgba(PANEL_SHADE).into(), PANEL_DROP),
        shadow(palette.border(), HAIRLINE_AROUND),
    ]
}

pub(super) fn header_shadow(palette: &Palette) -> Vec<BoxShadow> {
    vec![
        shadow(palette.border(), HAIRLINE_UNDER),
        shadow(rgba(HEADER_SHADE).into(), HEADER_DROP),
    ]
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::foundation::{Surface, Theme};

    fn shape(shadow: &BoxShadow) -> [f32; 3] {
        [shadow.offset.y, shadow.blur_radius, shadow.spread_radius].map(f32::from)
    }

    #[test]
    fn the_panel_and_its_header_cast_a_hairline_and_a_drop() {
        let palette = Theme::default().palette(Surface::Window);
        let panel: Vec<_> = panel_shadow(&palette).iter().map(shape).collect();
        let header: Vec<_> = header_shadow(&palette).iter().map(shape).collect();
        assert_eq!(panel, [[30.0, 90.0, -20.0], [0.0, 0.0, 1.0]]);
        assert_eq!(header, [[1.0, 0.0, 0.0], [12.0, 40.0, -24.0]]);
    }
}
