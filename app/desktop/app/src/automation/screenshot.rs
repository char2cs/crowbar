use std::io::Cursor;

use gpui::Window;
use image::{ImageFormat, RgbaImage};

use crate::automation::screenshot_error::ScreenshotError;

const BYTES_PER_PIXEL: usize = 4;
const OPAQUE: u8 = 255;

type Capture = ((u32, u32), Vec<u8>);

pub(crate) fn capture(window: &Window) -> Result<Vec<u8>, ScreenshotError> {
    let (size, bgra) = grab(window)?;
    png(size, &bgra)
}

pub(crate) fn png(
    (width, height): (u32, u32),
    bgra: &[u8],
) -> Result<Vec<u8>, ScreenshotError> {
    let columns = usize::try_from(width).unwrap_or(usize::MAX);
    let rows = usize::try_from(height).unwrap_or(usize::MAX);
    let expected = columns.saturating_mul(rows).saturating_mul(BYTES_PER_PIXEL);
    if bgra.len() != expected {
        return Err(wrong_size(bgra, expected));
    }
    let rgba = bgra
        .as_chunks::<BYTES_PER_PIXEL>()
        .0
        .iter()
        .flat_map(|&[blue, green, red, _]| [red, green, blue, OPAQUE])
        .collect();
    let image =
        RgbaImage::from_raw(width, height, rgba).ok_or_else(|| wrong_size(bgra, expected))?;
    let mut bytes = Cursor::new(Vec::new());
    image.write_to(&mut bytes, ImageFormat::Png)?;
    Ok(bytes.into_inner())
}

fn wrong_size(
    bgra: &[u8],
    expected: usize,
) -> ScreenshotError {
    ScreenshotError::Size {
        actual: bgra.len(),
        expected,
    }
}

#[cfg(target_os = "linux")]
fn grab(window: &Window) -> Result<Capture, ScreenshotError> {
    use raw_window_handle::{HasWindowHandle, RawWindowHandle};
    use x11rb::protocol::xproto::{ConnectionExt as _, ImageFormat as XImageFormat};

    fn refused(error: impl std::fmt::Display) -> ScreenshotError {
        ScreenshotError::Display(error.to_string())
    }

    let handle = HasWindowHandle::window_handle(window).map_err(refused)?;
    let RawWindowHandle::Xcb(xcb) = handle.as_raw() else {
        return Err(ScreenshotError::NotX11);
    };
    let id = xcb.window.get();
    let (connection, _) = x11rb::connect(None).map_err(refused)?;
    let size = connection
        .get_geometry(id)
        .map_err(refused)?
        .reply()
        .map_err(refused)?;
    let image = connection
        .get_image(
            XImageFormat::Z_PIXMAP,
            id,
            0,
            0,
            size.width,
            size.height,
            u32::MAX,
        )
        .map_err(refused)?
        .reply()
        .map_err(refused)?;
    Ok(((u32::from(size.width), u32::from(size.height)), image.data))
}

#[cfg(not(target_os = "linux"))]
fn grab(_: &Window) -> Result<Capture, ScreenshotError> {
    Err(ScreenshotError::Unsupported)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn decoded(bytes: &[u8]) -> RgbaImage {
        image::load_from_memory_with_format(bytes, ImageFormat::Png)
            .unwrap()
            .to_rgba8()
    }

    #[test]
    fn a_capture_becomes_an_opaque_rgba_png_of_the_same_size() {
        let bgra = [10, 20, 30, 0, 40, 50, 60, 7];
        let image = decoded(&png((2, 1), &bgra).unwrap());
        assert_eq!(image.dimensions(), (2, 1), "size");
        assert_eq!(
            image.into_raw(),
            [30, 20, 10, 255, 60, 50, 40, 255],
            "channels"
        );
    }

    #[test]
    fn a_capture_of_the_wrong_length_is_refused() {
        assert!(matches!(
            png((2, 2), &[0; 8]),
            Err(ScreenshotError::Size {
                actual: 8,
                expected: 16
            })
        ));
    }
}
