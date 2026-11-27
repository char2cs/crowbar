use image::{ImageError, ImageFormat};

const PIXEL: usize = 4;
const MAX_SIDE: u32 = 4096;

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

    pub(crate) fn decode(png: &[u8]) -> Result<Self, ImageError> {
        let image = image::load_from_memory_with_format(png, ImageFormat::Png)?.into_rgba8();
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

    pub(crate) fn nearest(
        &self,
        side: f64,
    ) -> Self {
        let wanted = side.round();
        let found = (1..MAX_SIDE).find(|&side| f64::from(side) >= wanted);
        let side = found.unwrap_or(MAX_SIDE);
        let stride = index(self.width) * PIXEL;
        let picks = (0..side).map(|to| index((2 * to + 1) * self.height / (2 * side)));
        let rows = picks.filter_map(|from| self.bgra.chunks_exact(stride).nth(from));
        let bgra = rows.flat_map(|row| squeezed(row, side)).copied().collect();
        Self {
            width: side,
            height: side,
            bgra,
        }
    }
}

fn squeezed(
    row: &[u8],
    side: u32,
) -> impl Iterator<Item = &u8> {
    let (pixels, _) = row.as_chunks::<PIXEL>();
    let width = pixels.len();
    let picks = (0..side).map(move |to| (2 * index(to) + 1) * width / (2 * index(side)));
    picks.filter_map(|from| pixels.get(from)).flatten()
}

fn index(value: u32) -> usize {
    usize::try_from(value).unwrap_or(usize::MAX)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::texture::TextureKind;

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
            (Denim, 1.0, 200),
            (Denim, 2.0, 200),
            (Tweed, 1.0, 100),
            (Tweed, 1.25, 150),
            (Tweed, 1.5, 150),
            (Tweed, 2.0, 200),
            (Tweed, 3.0, 200),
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
    fn a_smooth_texture_is_its_source_image() {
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
    fn no_texture_has_no_tile() {
        assert!(matches!(TextureKind::None.tile(2.0), Ok(None)), "none");
    }
}
