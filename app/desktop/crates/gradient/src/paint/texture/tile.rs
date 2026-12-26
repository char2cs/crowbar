use image::imageops::{self, FilterType};
use image::{ImageError, ImageFormat, RgbaImage};

const PIXEL: usize = 4;
const MAX_SIDE: u32 = 4096;
const WRAP: u32 = 3;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Tile {
    width: u32,
    height: u32,
    bgra: Vec<u8>,
}

impl Tile {
    pub fn width(&self) -> u32 {
        self.width
    }

    pub fn height(&self) -> u32 {
        self.height
    }

    pub fn bgra(&self) -> &[u8] {
        &self.bgra
    }

    pub(crate) fn decode(
        png: &[u8],
        side: f64,
        filter: FilterType,
    ) -> Result<Self, ImageError> {
        let source = image::load_from_memory_with_format(png, ImageFormat::Png)?.into_rgba8();
        let image = resized(&source, side, filter);
        let (width, height) = image.dimensions();
        let mut bgra = image.into_raw();
        let (pixels, _) = bgra.as_chunks_mut::<PIXEL>();
        for pixel in pixels.iter_mut() {
            pixel.swap(0, 2);
        }
        Ok(Self {
            width,
            height,
            bgra,
        })
    }
}

fn resized(
    source: &RgbaImage,
    side: f64,
    filter: FilterType,
) -> RgbaImage {
    let wanted = side.round();
    let found = (1..MAX_SIDE).find(|&side| f64::from(side) >= wanted);
    let side = found.unwrap_or(MAX_SIDE);
    let (width, height) = source.dimensions();
    let tiled = RgbaImage::from_fn(width * WRAP, height * WRAP, |x, y| {
        *source.get_pixel(x % width, y % height)
    });
    let scaled = imageops::resize(&tiled, side * WRAP, side * WRAP, filter);
    imageops::crop_imm(&scaled, side, side, side, side).to_image()
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use super::*;
    use crate::paint::texture::TextureKind;

    type Smooth = (TextureKind, f32, [u8; 3]);

    fn tile(
        kind: TextureKind,
        scale: f32,
    ) -> Tile {
        let found = kind.tile(scale).expect("a readable texture");
        found.expect("a tile")
    }

    fn alpha(
        tile: &Tile,
        column: usize,
        row: usize,
    ) -> u8 {
        let width = usize::try_from(tile.width()).expect("a width");
        let from = (row * width + column) * 4;
        let pixel = tile.bgra().get(from..from + 4).expect("inside");
        assert_eq!(pixel[..3], [0, 0, 0], "black");
        pixel[3]
    }

    #[test]
    fn each_texture_comes_at_zens_tile_for_the_scale() {
        use TextureKind::{Denim, Grain, Sand, Tweed};
        const CASES: &[(TextureKind, f32, u32)] = &[
            (Grain, 1.0, 155),
            (Grain, 1.5, 233),
            (Grain, 2.0, 310),
            (Sand, 1.0, 100),
            (Sand, 2.0, 200),
            (Denim, 1.0, 100),
            (Denim, 1.5, 150),
            (Denim, 2.0, 200),
            (Tweed, 1.0, 100),
            (Tweed, 1.25, 125),
            (Tweed, 1.5, 150),
            (Tweed, 2.0, 200),
            (Tweed, 3.0, 300),
        ];
        for &(kind, scale, side) in CASES {
            let found = tile(kind, scale);
            assert_eq!(
                (found.width(), found.height()),
                (side, side),
                "{kind:?} at {scale}"
            );
            let bytes = usize::try_from(side * side * 4).expect("a length");
            assert_eq!(found.bgra().len(), bytes, "{kind:?} at {scale}");
        }
    }

    #[test]
    fn a_pixelated_texture_picks_the_nearest_source_pixel() {
        let (full, half) = (tile(TextureKind::Grain, 2.0), tile(TextureKind::Grain, 1.0));
        let source = [alpha(&full, 0, 0), alpha(&full, 1, 1), alpha(&full, 3, 5)];
        assert_eq!(source, [50, 26, 76], "grain at 2");
        assert_eq!(alpha(&half, 0, 0), 26, "source (1, 1)");
        assert_eq!(alpha(&half, 1, 2), 76, "source (3, 5)");
        assert_eq!(alpha(&half, 154, 154), 83, "source (309, 309)");
        let sand = tile(TextureKind::Sand, 1.0);
        assert_eq!(
            (alpha(&sand, 0, 0), alpha(&sand, 1, 2)),
            (13, 34),
            "sand at 1"
        );
    }

    #[test]
    fn a_resampled_tile_holds_only_source_pixels() {
        let colours = |tile: &Tile| -> BTreeSet<[u8; 4]> {
            let (pixels, _) = tile.bgra().as_chunks::<4>();
            pixels.iter().copied().collect()
        };
        let png = include_bytes!("../../../assets/grain-bg.png");
        let file = Tile::decode(png, 310.0, FilterType::Nearest).expect("a readable texture");
        let resampled = colours(&tile(TextureKind::Grain, 1.0));
        assert!(resampled.is_subset(&colours(&file)), "blended pixels");
    }

    #[test]
    fn a_smooth_texture_at_its_file_size_is_the_file() {
        const CASES: &[Smooth] = &[
            (TextureKind::Denim, 2.0, [15, 45, 23]),
            (TextureKind::Tweed, 1.0, [78, 82, 72]),
            (TextureKind::Tweed, 1.5, [81, 76, 66]),
            (TextureKind::Tweed, 2.0, [82, 72, 76]),
        ];
        for &(kind, scale, expected) in CASES {
            let found = tile(kind, scale);
            let pixels = [
                alpha(&found, 0, 0),
                alpha(&found, 1, 1),
                alpha(&found, 3, 5),
            ];
            assert_eq!(pixels, expected, "{kind:?} at {scale}");
        }
    }

    #[test]
    fn a_smooth_resample_blends_across_the_seam() {
        let source = RgbaImage::from_fn(4, 4, |x, _| match x {
            3 => image::Rgba([255; 4]),
            _ => image::Rgba([0, 0, 0, 255]),
        });
        let mut png = std::io::Cursor::new(Vec::new());
        source
            .write_to(&mut png, ImageFormat::Png)
            .expect("encoded");
        let halved =
            Tile::decode(png.get_ref(), 2.0, FilterType::Triangle).expect("a readable texture");
        let left = halved.bgra().first().copied().expect("a pixel");
        assert!(left > 0, "the white column before it wraps in: {left}");
    }

    #[test]
    fn no_texture_has_no_tile() {
        assert!(matches!(TextureKind::None.tile(2.0), Ok(None)), "none");
    }
}
