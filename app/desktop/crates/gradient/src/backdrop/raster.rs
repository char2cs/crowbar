use crate::backdrop::Fill;
use crate::backdrop::sampler::Sampler;
use crate::rgb::{Rgba, byte};

const COLUMNS: u32 = 256;
const MAX_ROWS: u32 = 4096;
const PIXEL: usize = 4;
const BYTE_SCALE: f64 = 255.0;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Raster {
    width: u32,
    height: u32,
    bgra: Vec<u8>,
}

impl Raster {
    pub const BORDER: u32 = 1;

    /// The sample rows a gradient of this size is drawn with.
    pub fn rows_for(size: [f64; 2]) -> u32 {
        rows(size.map(|side| side.max(1.0)))
    }

    pub fn of(
        fill: &Fill,
        size: [f64; 2],
    ) -> Self {
        let size = size.map(|side| side.max(1.0));
        let cells = [COLUMNS, rows(size)];
        let [width, height] = cells.map(|inner| inner + 2 * Self::BORDER);
        let sampler = Sampler::new(fill, size);
        let texels = (0..height).flat_map(|row| (0..width).map(move |column| [column, row]));
        let colors = texels.map(|texel| sampler.at(centre(texel, cells, size)));
        let length = usize::try_from(width * height).map_or(0, |texels| texels * PIXEL);
        let mut pixels = Vec::with_capacity(length);
        pixels.extend(colors.flat_map(bgra));
        Self {
            width,
            height,
            bgra: pixels,
        }
    }

    pub fn width(&self) -> u32 {
        self.width
    }

    pub fn height(&self) -> u32 {
        self.height
    }

    pub fn into_bgra(self) -> Vec<u8> {
        self.bgra
    }
}

fn rows([width, height]: [f64; 2]) -> u32 {
    let wanted = (f64::from(COLUMNS) * height / width).round();
    let found = (1..MAX_ROWS).find(|&row| f64::from(row) >= wanted);
    found.unwrap_or(MAX_ROWS)
}

fn centre(
    texel: [u32; 2],
    cells: [u32; 2],
    size: [f64; 2],
) -> [f64; 2] {
    let along = |texel: u32, cells: u32, side: f64| {
        let inner = texel.clamp(Raster::BORDER, cells + Raster::BORDER - 1) - Raster::BORDER;
        (f64::from(inner) + 0.5) * side / f64::from(cells)
    };
    let ([column, row], [columns, rows], [width, height]) = (texel, cells, size);
    [along(column, columns, width), along(row, rows, height)]
}

fn bgra(color: Rgba) -> [u8; PIXEL] {
    let [red, green, blue] = color.channels().map(byte);
    [blue, green, red, byte(color.alpha() * BYTE_SCALE)]
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::rgb::Rgba;

    type Sized = ([f64; 2], (u32, u32));

    const SIZE: [f64; 2] = [1400.0, 900.0];

    fn two_stops() -> Fill {
        Fill::Blend {
            base: vec![
                Rgba::new([255.0, 10.0, 0.0], 0.5),
                Rgba::new([0.0, 20.0, 255.0], 0.5),
            ],
            overlay: Vec::new(),
        }
    }

    fn texel(
        raster: &Raster,
        column: usize,
        row: usize,
    ) -> &[u8] {
        let width = usize::try_from(raster.width()).expect("a width");
        let from = (row * width + column) * 4;
        raster.bgra.get(from..from + 4).expect("inside")
    }

    const CASES: &[Sized] = &[
        (SIZE, (258, 167)),
        ([1000.0, 1000.0], (258, 258)),
        ([800.0, 1200.0], (258, 386)),
        ([100_000.0, 10.0], (258, 3)),
        ([0.0, 0.0], (258, 258)),
    ];

    #[test]
    fn it_samples_256_columns_inside_a_border() {
        for &(size, (width, height)) in CASES {
            let raster = Raster::of(&two_stops(), size);
            assert_eq!(
                (raster.width(), raster.height()),
                (width, height),
                "{size:?}"
            );
            assert_eq!(raster.width() - 2 * Raster::BORDER, 256, "{size:?}");
            let bytes = usize::try_from(width * height * 4).expect("a length");
            assert_eq!(raster.bgra.len(), bytes, "{size:?}");
            assert_eq!(Raster::rows_for(size), height - 2, "{size:?}");
        }
    }

    #[test]
    fn the_border_repeats_the_edge_texels() {
        let raster = Raster::of(&two_stops(), SIZE);
        for column in 0..258 {
            assert_eq!(
                texel(&raster, column, 0),
                texel(&raster, column, 1),
                "top {column}"
            );
            assert_eq!(
                texel(&raster, column, 166),
                texel(&raster, column, 165),
                "bottom {column}"
            );
        }
        for row in 0..167 {
            assert_eq!(texel(&raster, 0, row), texel(&raster, 1, row), "left {row}");
            assert_eq!(
                texel(&raster, 257, row),
                texel(&raster, 256, row),
                "right {row}"
            );
        }
    }

    #[test]
    fn each_texel_is_the_sample_at_its_centre_in_bgra() {
        let fill = two_stops();
        let raster = Raster::of(&fill, SIZE);
        let color = fill.sample([99.5 * 1400.0 / 256.0, 49.5 * 900.0 / 165.0], SIZE);
        let [red, green, blue] = color.channels().map(byte);
        assert_eq!(
            texel(&raster, 100, 50),
            [blue, green, red, 128],
            "{color:?}"
        );
    }
}
