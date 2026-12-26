use std::sync::Arc;

use gpui::{Bounds, Corners, Pixels, RenderImage, Rgba, Window};

const MAX_SIDE: u16 = 4096;
const HALF_STEP: f32 = 0.5 / 255.0;
const CHANNELS: usize = 4;

pub(crate) fn device_side(
    logical: f32,
    scale: f32,
) -> u16 {
    let wanted = (logical * scale).round();
    let found = (1..MAX_SIDE).find(|&side| f32::from(side) >= wanted);
    found.unwrap_or(MAX_SIDE)
}

pub(crate) fn square(
    side: u16,
    shade: impl Fn([f32; 2]) -> Rgba,
) -> Option<Arc<RenderImage>> {
    let centre = |index: u16| f32::from(index) + 0.5;
    let rows = (0..side).flat_map(|y| (0..side).map(move |x| [centre(x), centre(y)]));
    let bgra: Vec<u8> = rows.flat_map(|at| texel(shade(at))).collect();
    let pixels = image::RgbaImage::from_raw(side.into(), side.into(), bgra)?;
    Some(Arc::new(RenderImage::new([image::Frame::new(pixels)])))
}

pub(crate) fn blit(
    window: &mut Window,
    placed: (Bounds<Pixels>, Bounds<Pixels>),
    corner: Pixels,
    image: Arc<RenderImage>,
) {
    let (visible, image_bounds) = placed;
    let corners = Corners::all(corner);
    let painted = window.paint_image(visible, image_bounds, corners, image, 0, false);
    if let Err(error) = painted {
        tracing::warn!(%error, "a picker image could not be painted");
    }
}

fn texel(color: Rgba) -> [u8; CHANNELS] {
    let lifted = |channel: f32| (channel + HALF_STEP).min(1.0);
    let rounded = Rgba {
        r: lifted(color.r),
        g: lifted(color.g),
        b: lifted(color.b),
        a: lifted(color.a),
    };
    let [r, g, b, a] = u32::from(rounded).to_be_bytes();
    [b, g, r, a]
}

#[cfg(test)]
mod tests {
    use gpui::rgba;

    use super::*;

    #[test]
    fn a_square_holds_its_pixels_as_bgra_rows() {
        let image = square(2, |[x, y]| match (x < 1.0, y < 1.0) {
            (true, true) => rgba(0x1122_331a),
            _ => rgba(0x0000_0000),
        });
        let image = image.expect("an image");
        let bytes = image.as_bytes(0).expect("a frame");
        assert_eq!(bytes.len(), 16, "four texels");
        assert_eq!(bytes[..4], [0x33, 0x22, 0x11, 0x1a], "the first");
        assert_eq!(bytes[4..8], [0, 0, 0, 0], "the second");
    }

    #[test]
    fn a_device_side_is_the_rounded_length() {
        const CASES: &[(f32, f32, u16)] = &[
            (342.0, 1.0, 342),
            (26.0, 2.0, 52),
            (26.0, 1.25, 33),
            (0.0, 1.0, 1),
            (9_999.0, 1.0, 4096),
        ];
        for &(logical, scale, side) in CASES {
            assert_eq!(device_side(logical, scale), side, "{logical} at {scale}");
        }
    }
}
