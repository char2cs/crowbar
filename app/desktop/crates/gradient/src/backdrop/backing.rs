use crate::space_theme::MIN_OPACITY;

const TRANSLUCENT_FLOOR: f64 = 0.3;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Backing {
    Translucent,
    Opaque,
}

impl Backing {
    pub fn opacity_floor(self) -> f64 {
        match self {
            Self::Translucent => TRANSLUCENT_FLOOR,
            Self::Opaque => MIN_OPACITY,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_see_through_window_starts_its_opacity_higher() {
        assert!(
            (Backing::Translucent.opacity_floor() - 0.3).abs() < 1e-9,
            "translucent"
        );
        assert!(
            (Backing::Opaque.opacity_floor() - 0.25).abs() < 1e-9,
            "opaque"
        );
    }
}
