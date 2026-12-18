use image::imageops::FilterType;
use serde::{Deserialize, Serialize};

use crate::paint::texture::{Error, Tile};

const GRAIN: &[u8] = include_bytes!("../../../assets/grain-bg.png");
const SAND: &[u8] = include_bytes!("../../../assets/sand-bg.png");
const DENIM: &[u8] = include_bytes!("../../../assets/denim-bg.png");
const TWEED_1X: &[u8] = include_bytes!("../../../assets/tweed-bg-1x.png");
const TWEED_1_5X: &[u8] = include_bytes!("../../../assets/tweed-bg-1.5x.png");
const TWEED_2X: &[u8] = include_bytes!("../../../assets/tweed-bg.png");
const SINGLE_SCALE: f64 = 1.0;
const MIDDLE_SCALE: f64 = 1.5;
const GRAIN_TILE: f64 = 155.0;
const SMALL_TILE: f64 = 100.0;
const GRAIN_ALPHA: f64 = 0.7;
const SAND_ALPHA: f64 = 0.3;
const WOVEN_ALPHA: f64 = 0.85;
const GRAIN_SHADE: f64 = 0.268;
const SAND_SHADE: f64 = 0.197;
const DENIM_SHADE: f64 = 0.22;
const TWEED_SHADE: f64 = 0.294;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum TextureKind {
    None,
    #[default]
    Grain,
    Sand,
    Denim,
    Tweed,
}

impl TextureKind {
    pub const ALL: [Self; 5] = [
        Self::None,
        Self::Grain,
        Self::Sand,
        Self::Denim,
        Self::Tweed,
    ];

    pub fn tile_size(self) -> f64 {
        match self {
            Self::None | Self::Grain => GRAIN_TILE,
            Self::Sand | Self::Denim | Self::Tweed => SMALL_TILE,
        }
    }

    pub fn alpha(self) -> f64 {
        match self {
            Self::None => 0.0,
            Self::Grain => GRAIN_ALPHA,
            Self::Sand => SAND_ALPHA,
            Self::Denim | Self::Tweed => WOVEN_ALPHA,
        }
    }

    pub(crate) fn shade(self) -> f64 {
        match self {
            Self::None => 0.0,
            Self::Grain => GRAIN_SHADE,
            Self::Sand => SAND_SHADE,
            Self::Denim => DENIM_SHADE,
            Self::Tweed => TWEED_SHADE,
        }
    }

    pub fn tile(
        self,
        scale_factor: f32,
    ) -> Result<Option<Tile>, Error> {
        let scale = f64::from(scale_factor);
        let side = self.tile_size() * scale;
        let filter = match self {
            Self::Grain | Self::Sand => FilterType::Nearest,
            Self::None | Self::Denim | Self::Tweed => FilterType::Triangle,
        };
        let decoded = self.png(scale).map(|png| Tile::decode(png, side, filter));
        decoded.transpose().map_err(|source| Error::Decode {
            texture: self,
            source,
        })
    }

    fn png(
        self,
        scale: f64,
    ) -> Option<&'static [u8]> {
        match self {
            Self::None => None,
            Self::Grain => Some(GRAIN),
            Self::Sand => Some(SAND),
            Self::Denim => Some(DENIM),
            Self::Tweed if scale <= SINGLE_SCALE => Some(TWEED_1X),
            Self::Tweed if scale <= MIDDLE_SCALE => Some(TWEED_1_5X),
            Self::Tweed => Some(TWEED_2X),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_texture_has_zens_tile_and_alpha() {
        const CASES: &[(TextureKind, f64, f64)] = &[
            (TextureKind::None, 155.0, 0.0),
            (TextureKind::Grain, 155.0, 0.7),
            (TextureKind::Sand, 100.0, 0.3),
            (TextureKind::Denim, 100.0, 0.85),
            (TextureKind::Tweed, 100.0, 0.85),
        ];
        assert_eq!(
            TextureKind::ALL.as_slice(),
            CASES.iter().map(|case| case.0).collect::<Vec<_>>(),
            "order"
        );
        for &(kind, size, alpha) in CASES {
            assert!((kind.tile_size() - size).abs() < 1e-9, "{kind:?} size");
            assert!((kind.alpha() - alpha).abs() < 1e-9, "{kind:?} alpha");
        }
    }

    fn mean_alpha(kind: TextureKind) -> f64 {
        let Some(png) = kind.png(2.0) else {
            return 0.0;
        };
        let tile = image::load_from_memory(png).expect("a png").into_rgba8();
        let alpha = tile.pixels().map(|pixel| u64::from(pixel.0[3]));
        let count = u64::from(tile.width() * tile.height());
        let mean = u32::try_from(alpha.sum::<u64>() * 1000 / count).expect("small");
        f64::from(mean) / 255_000.0
    }

    #[test]
    fn each_shade_is_what_its_tile_darkens_by() {
        for kind in TextureKind::ALL {
            let found = mean_alpha(kind);
            assert!((kind.shade() - found).abs() < 0.002, "{kind:?}: {found}");
        }
    }
}
