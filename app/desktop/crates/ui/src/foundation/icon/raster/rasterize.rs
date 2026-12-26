use std::sync::Arc;

use gpui::{
    Bounds, DevicePixels, Image, ImageCacheError, ObjectFit, Pixels, Point, RenderImage, Size,
    SvgRenderer, SvgSize, size,
};
use image::imageops::{FilterType, resize};
use image::{Frame, ImageFormat, Rgba, RgbaImage};

const SHAPE_PROBE: DevicePixels = DevicePixels(512);
const OPAQUE: u32 = 255;
const HALF: u32 = OPAQUE / 2;

type Raster = Result<Arc<RenderImage>, ImageCacheError>;

fn fitted(
    shape: Size<DevicePixels>,
    frame: Size<DevicePixels>,
    fit: &ObjectFit,
) -> Size<DevicePixels> {
    let frame = Bounds {
        origin: Point::default(),
        size: frame.map(|side| Pixels::from(u32::from(side))),
    };
    let placed = fit.get_bounds(frame, shape).size.to_device_pixels(1.0);
    placed.map(|side| DevicePixels(side.0.max(1)))
}

pub(crate) fn svg_raster(
    renderer: &SvgRenderer,
    svg: &[u8],
    (frame, fit): (Size<DevicePixels>, &ObjectFit),
) -> Raster {
    let parsed = renderer.parse_svg(svg)?;
    let direct = renderer.render_parsed(&parsed, SvgSize::Size(frame))?;
    if direct.size(0) == frame {
        return Ok(direct);
    }
    let probe = SvgSize::Size(size(SHAPE_PROBE, SHAPE_PROBE));
    let shape = renderer.render_parsed(&parsed, probe)?.size(0);
    let exact = SvgSize::ExactSize(fitted(shape, frame, fit));
    Ok(renderer.render_parsed(&parsed, exact)?)
}

pub(crate) fn logo_raster(
    renderer: &SvgRenderer,
    bytes: Vec<u8>,
    frame: Size<DevicePixels>,
) -> Raster {
    let Ok(format) = image::guess_format(&bytes) else {
        return svg_raster(renderer, &bytes, (frame, &ObjectFit::Cover));
    };
    let Some(format) = decodable(format) else {
        return Err(ImageCacheError::Asset("unsupported logo format".into()));
    };
    let full = Image::from_bytes(format, bytes).to_image_data(renderer.clone())?;
    Ok(shrunk(&full, frame).unwrap_or(full))
}

fn decodable(format: ImageFormat) -> Option<gpui::ImageFormat> {
    match format {
        ImageFormat::Png => Some(gpui::ImageFormat::Png),
        ImageFormat::Jpeg => Some(gpui::ImageFormat::Jpeg),
        ImageFormat::WebP => Some(gpui::ImageFormat::Webp),
        ImageFormat::Gif => Some(gpui::ImageFormat::Gif),
        ImageFormat::Bmp => Some(gpui::ImageFormat::Bmp),
        ImageFormat::Tiff => Some(gpui::ImageFormat::Tiff),
        ImageFormat::Ico => Some(gpui::ImageFormat::Ico),
        ImageFormat::Pnm => Some(gpui::ImageFormat::Pnm),
        _ => None,
    }
}

fn shrunk(
    full: &RenderImage,
    frame: Size<DevicePixels>,
) -> Option<Arc<RenderImage>> {
    let source = full.size(0);
    let target = fitted(source, frame, &ObjectFit::Cover);
    if target.width >= source.width {
        return None;
    }
    let (width, height) = (u32::from(source.width), u32::from(source.height));
    let mut pixels = RgbaImage::from_raw(width, height, full.as_bytes(0)?.to_vec())?;
    pixels.pixels_mut().for_each(premultiply);
    let (width, height) = (u32::from(target.width), u32::from(target.height));
    let mut small = resize(&pixels, width, height, FilterType::Lanczos3);
    small.pixels_mut().for_each(unpremultiply);
    Some(Arc::new(RenderImage::new([Frame::new(small)])))
}

fn premultiply(pixel: &mut Rgba<u8>) {
    let [first, second, third, alpha] = &mut pixel.0;
    let cover = u32::from(*alpha);
    for channel in [first, second, third] {
        let scaled = (u32::from(*channel) * cover + HALF) / OPAQUE;
        *channel = u8::try_from(scaled).unwrap_or(u8::MAX);
    }
}

fn unpremultiply(pixel: &mut Rgba<u8>) {
    let [first, second, third, alpha] = &mut pixel.0;
    let cover = u32::from(*alpha);
    for channel in [first, second, third] {
        let scaled = (u32::from(*channel) * OPAQUE + cover / 2).checked_div(cover);
        *channel = u8::try_from(scaled.unwrap_or(0)).unwrap_or(u8::MAX);
    }
}

#[cfg(test)]
mod tests {
    use std::io::Cursor;

    use gpui::TestAppContext;
    use image::codecs::gif::GifEncoder;

    use super::*;

    type Drawing = (&'static str, ObjectFit, (i32, i32));
    type Shrink = ((u32, u32), (i32, i32));

    fn device(
        width: i32,
        height: i32,
    ) -> Size<DevicePixels> {
        size(DevicePixels(width), DevicePixels(height))
    }

    fn png(pixels: &RgbaImage) -> Vec<u8> {
        let mut bytes = Cursor::new(Vec::new());
        pixels
            .write_to(&mut bytes, ImageFormat::Png)
            .expect("encodes");
        bytes.into_inner()
    }

    fn two_frame_gif() -> Vec<u8> {
        let mut bytes = Vec::new();
        let mut encoder = GifEncoder::new(&mut bytes);
        for ink in [Rgba([255, 0, 0, 255]), Rgba([0, 0, 255, 255])] {
            let frame = Frame::new(RgbaImage::from_pixel(64, 64, ink));
            encoder.encode_frame(frame).expect("encodes");
        }
        drop(encoder);
        bytes
    }

    fn raster(
        cx: &mut TestAppContext,
        bytes: Vec<u8>,
        frame: Size<DevicePixels>,
    ) -> Raster {
        cx.update(|cx| logo_raster(&cx.svg_renderer(), bytes, frame))
    }

    fn drawing(
        cx: &mut TestAppContext,
        svg: &str,
        fit: &ObjectFit,
    ) -> Size<DevicePixels> {
        let frame = (device(14, 14), fit);
        let drawn = cx.update(|cx| svg_raster(&cx.svg_renderer(), svg.as_bytes(), frame));
        drawn.expect("rasterizes").size(0)
    }

    #[gpui::test]
    fn artwork_takes_the_pixels_of_its_frame(cx: &mut TestAppContext) {
        const WIDE: &str = r#"<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 50"><path d="M0 0h100v50H0z"/></svg>"#;
        const TALL: &str = r#"<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 50 100"><path d="M0 0h50v100H0z"/></svg>"#;
        const SQUARE: &str = r#"<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h24v24H0z"/></svg>"#;
        const CASES: [Drawing; 6] = [
            (SQUARE, ObjectFit::Contain, (14, 14)),
            (SQUARE, ObjectFit::Cover, (14, 14)),
            (WIDE, ObjectFit::Contain, (14, 7)),
            (WIDE, ObjectFit::Cover, (28, 14)),
            (TALL, ObjectFit::Contain, (7, 14)),
            (TALL, ObjectFit::Cover, (14, 28)),
        ];
        for (svg, fit, (width, height)) in CASES {
            let drawn = drawing(cx, svg, &fit);
            assert_eq!(drawn, device(width, height), "{svg}");
        }
    }

    #[gpui::test]
    fn a_logo_is_shrunk_to_cover_its_frame_and_never_enlarged(cx: &mut TestAppContext) {
        const CASES: [Shrink; 4] = [
            ((64, 64), (16, 16)),
            ((64, 32), (32, 16)),
            ((8, 8), (8, 8)),
            ((8, 400), (8, 400)),
        ];
        for ((width, height), (wide, high)) in CASES {
            let source = RgbaImage::from_pixel(width, height, Rgba([10, 200, 30, 255]));
            let drawn = raster(cx, png(&source), device(16, 16)).expect("decodes");
            assert_eq!(drawn.size(0), device(wide, high), "{width}x{height}");
            let first = drawn.as_bytes(0).and_then(|bytes| bytes.get(..4));
            assert_eq!(first, Some([30, 200, 10, 255].as_slice()), "BGRA kept");
        }
    }

    fn half_clear(
        x: u32,
        _y: u32,
    ) -> Rgba<u8> {
        let alpha = u8::from(x < 30) * u8::MAX;
        let other = alpha;
        Rgba([u8::MAX, other, other, alpha])
    }

    #[gpui::test]
    fn the_colour_of_transparent_pixels_does_not_bleed_into_the_edges(cx: &mut TestAppContext) {
        let source = RgbaImage::from_fn(64, 64, half_clear);
        let drawn = raster(cx, png(&source), device(16, 16)).expect("decodes");
        let bytes = drawn.as_bytes(0).expect("one frame");
        let (pixels, _) = bytes.as_chunks::<4>();
        let visible: Vec<_> = pixels.iter().filter(|pixel| pixel[3] > 16).collect();
        assert!(visible.iter().any(|pixel| pixel[3] < 255), "a soft edge");
        for pixel in visible {
            assert!(pixel[..3].iter().all(|channel| *channel > 240), "{pixel:?}");
        }
    }

    #[gpui::test]
    fn an_animated_logo_keeps_the_first_frame_it_showed(cx: &mut TestAppContext) {
        let drawn = raster(cx, two_frame_gif(), device(16, 16)).expect("decodes");
        assert_eq!((drawn.frame_count(), drawn.size(0)), (1, device(16, 16)));
        let first = drawn.as_bytes(0).and_then(|bytes| bytes.get(..4));
        assert_eq!(first, Some([0, 0, 255, 255].as_slice()), "the red frame");
    }

    #[gpui::test]
    fn bytes_that_are_no_image_are_an_error(cx: &mut TestAppContext) {
        let truncated = png(&RgbaImage::new(64, 64))[..20].to_vec();
        for bytes in [b"not an image".to_vec(), truncated, Vec::new()] {
            assert!(raster(cx, bytes, device(16, 16)).is_err());
        }
    }
}
