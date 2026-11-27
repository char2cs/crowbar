use serde::{Deserialize, Serialize};

const GRAIN_TILE: f64 = 155.0;
const SMALL_TILE: f64 = 100.0;
const GRAIN_ALPHA: f64 = 0.7;
const SAND_ALPHA: f64 = 0.3;
const WOVEN_ALPHA: f64 = 0.85;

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
}
