use std::sync::Arc;

use gpui::{RenderImage, Rgba};

use crate::panes::surface::content::setting::single_precision::single_precision;

const BYTE: f64 = 255.0;

pub(crate) fn color_of(color: gradient::Rgba) -> Rgba {
    let [r, g, b] = color
        .channels()
        .map(|channel| single_precision(channel / BYTE));
    Rgba {
        r,
        g,
        b,
        a: single_precision(color.alpha()),
    }
}

pub(super) fn single_of(count: u32) -> f32 {
    f32::from(u16::try_from(count).unwrap_or(u16::MAX))
}

pub(super) fn image_of(
    [width, height]: [u32; 2],
    bgra: Vec<u8>,
) -> Option<Arc<RenderImage>> {
    let pixels = image::RgbaImage::from_raw(width, height, bgra)?;
    Some(Arc::new(RenderImage::new([image::Frame::new(pixels)])))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn colours_and_images_keep_their_channels_and_size() {
        let color = color_of(gradient::Rgba::new([255.0, 0.0, 0.0], 0.5));
        assert_eq!((color.r, color.g, color.a), (1.0, 0.0, 0.5));
        assert!((single_of(7) - 7.0).abs() < f32::EPSILON);
        let image = image_of([2, 3], vec![0; 24]).expect("six pixels");
        assert_eq!(u32::from(image.size(0).height), 3);
        assert!(image_of([2, 3], vec![0; 4]).is_none(), "too few bytes");
    }
}
