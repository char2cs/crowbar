mod contrast;
mod mixing;
mod rgba;

pub(crate) use contrast::blend;
pub use contrast::{contrast_ratio, readable_on_white, titles};
pub(crate) use mixing::mix_linear_exact;
pub use mixing::{mix_linear, mix_oklab};
pub use rgba::Rgba;

pub(crate) const CHANNELS: usize = 3;

#[derive(Debug, Clone, Copy, PartialEq, Eq, serde::Serialize, serde::Deserialize)]
pub struct Rgb([u8; CHANNELS]);

impl Rgb {
    pub(crate) const fn new(
        red: u8,
        green: u8,
        blue: u8,
    ) -> Self {
        Self([red, green, blue])
    }

    pub fn channels(self) -> [u8; CHANNELS] {
        self.0
    }

    pub(crate) fn exact(self) -> [f64; CHANNELS] {
        self.0.map(f64::from)
    }

    pub(crate) fn rounded(channels: [f64; CHANNELS]) -> Self {
        Self(channels.map(byte))
    }
}

impl From<[u8; CHANNELS]> for Rgb {
    fn from(channels: [u8; CHANNELS]) -> Self {
        Self(channels)
    }
}

pub(crate) fn combine(
    first: [f64; CHANNELS],
    second: [f64; CHANNELS],
    with: impl Fn(f64, f64) -> f64,
) -> [f64; CHANNELS] {
    let ([red, green, blue], [other_red, other_green, other_blue]) = (first, second);
    [
        with(red, other_red),
        with(green, other_green),
        with(blue, other_blue),
    ]
}

pub(crate) fn byte(value: f64) -> u8 {
    let target = value.round();
    (0..u8::BITS).rev().fold(0, |found, bit| {
        Some(found | (1 << bit))
            .filter(|candidate| f64::from(*candidate) <= target)
            .unwrap_or(found)
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn channels_round_half_up_and_saturate() {
        const CASES: &[(f64, u8)] = &[
            (-3.0, 0),
            (-0.4, 0),
            (0.49, 0),
            (0.5, 1),
            (127.49, 127),
            (229.5, 230),
            (254.5, 255),
            (300.0, 255),
            (f64::NAN, 0),
        ];
        for &(value, expected) in CASES {
            assert_eq!(byte(value), expected, "{value}");
            assert_eq!(
                Rgb::rounded([value; 3]).channels(),
                [expected; 3],
                "{value}"
            );
        }
        assert_eq!(Rgb::from([1, 2, 3]).channels(), [1, 2, 3], "from bytes");
    }
}
