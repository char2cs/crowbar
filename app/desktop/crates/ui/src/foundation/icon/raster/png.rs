use std::io::Cursor;

use gpui::{DevicePixels, ImageCacheError, ObjectFit, RenderImage, SvgRenderer, size};
use image::{ImageFormat, RgbaImage};

use crate::foundation::icon::raster::rasterize::svg_raster;

const UNREADABLE: &str = "the drawn artwork has no pixels";

pub fn png_of(
    svg: &str,
    side: u16,
    renderer: &SvgRenderer,
) -> Option<Vec<u8>> {
    let side = DevicePixels(i32::from(side));
    let frame = (size(side, side), &ObjectFit::Contain);
    let drawn = svg_raster(renderer, svg.as_bytes(), frame);
    drawn
        .and_then(|image| encoded(&image))
        .inspect_err(|error| tracing::warn!(%error, "artwork could not become a picture"))
        .ok()
}

fn encoded(image: &RenderImage) -> Result<Vec<u8>, ImageCacheError> {
    let unreadable = || ImageCacheError::Asset(UNREADABLE.into());
    let size = image.size(0);
    let pixels = image.as_bytes(0).ok_or_else(unreadable)?.to_vec();
    let (width, height) = (u32::from(size.width), u32::from(size.height));
    let mut pixels = RgbaImage::from_raw(width, height, pixels).ok_or_else(unreadable)?;
    pixels.pixels_mut().for_each(|pixel| pixel.0.swap(0, 2));
    let mut file = Cursor::new(Vec::new());
    pixels.write_to(&mut file, ImageFormat::Png)?;
    Ok(file.into_inner())
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;

    const SQUARE: &str = concat!(
        r#"<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8">"#,
        r#"<path d="M0 0h8v8h-8z" fill="COLOR"/></svg>"#
    );

    #[test]
    fn artwork_becomes_a_picture_in_its_colors() {
        const CASES: &[(&str, [u8; 4])] = &[
            ("#ff0000", [255, 0, 0, 255]),
            ("#0000ff", [0, 0, 255, 255]),
            ("currentColor", [0, 0, 0, 255]),
        ];
        let renderer = SvgRenderer::new(Arc::new(()));
        for &(color, pixel) in CASES {
            let file = png_of(&SQUARE.replace("COLOR", color), 24, &renderer).unwrap();
            let picture = image::load_from_memory_with_format(&file, ImageFormat::Png);
            let picture = picture.unwrap().into_rgba8();
            assert_eq!(picture.dimensions(), (24, 24), "{color}");
            assert_eq!(picture.get_pixel(12, 12).0, pixel, "{color}");
        }
        assert_eq!(png_of("no drawing", 24, &renderer), None);
    }
}
