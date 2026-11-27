use serde::{Deserialize, Serialize};

use crate::rgb::{Rgba, byte};

const BYTE_SCALE: f64 = 255.0;
const HEX_RADIX: u32 = 16;
const LONG_LABEL: usize = 7;
const SHORT: usize = 3;
const SHORT_ALPHA: usize = 4;
const LONG: usize = 6;
const LONG_ALPHA: usize = 8;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(try_from = "String", into = "String")]
pub struct CustomColor {
    label: String,
    color: Rgba,
}

impl CustomColor {
    pub fn parse(
        value: &str,
        opacity: f64,
    ) -> Option<Self> {
        let mut label = value.to_owned();
        let takes_alpha = opacity < 1.0 && label.starts_with('#') && label.len() == LONG_LABEL;
        if takes_alpha {
            label = format!("{label}{:02X}", byte(opacity * BYTE_SCALE));
        }
        if (SHORT..=LONG).contains(&label.len()) && is_hex(&label) {
            label.insert(0, '#');
        }
        let color = color_of(label.strip_prefix('#')?)?;
        Some(Self { label, color })
    }

    pub fn label(&self) -> &str {
        &self.label
    }

    pub fn color(&self) -> Rgba {
        self.color
    }
}

impl TryFrom<String> for CustomColor {
    type Error = &'static str;

    fn try_from(label: String) -> Result<Self, Self::Error> {
        Self::parse(&label, 1.0).ok_or("not a hex colour")
    }
}

impl From<CustomColor> for String {
    fn from(custom: CustomColor) -> Self {
        custom.label
    }
}

fn is_hex(digits: &str) -> bool {
    digits.bytes().all(|digit| digit.is_ascii_hexdigit())
}

fn color_of(digits: &str) -> Option<Rgba> {
    let full: String = match digits.len() {
        SHORT | SHORT_ALPHA => digits.chars().flat_map(|digit| [digit, digit]).collect(),
        LONG | LONG_ALPHA => digits.to_owned(),
        _ => return None,
    };
    let opaque = format!("{full:f<LONG_ALPHA$}");
    if !is_hex(digits) {
        return None;
    }
    let [red, green, blue, alpha] = u32::from_str_radix(&opaque, HEX_RADIX).ok()?.to_be_bytes();
    let channels = [red, green, blue].map(f64::from);
    Some(Rgba::new(channels, f64::from(alpha) / BYTE_SCALE))
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (&'static str, f64, Option<(&'static str, [u8; 3], f64)>);

    const CASES: &[Case] = &[
        ("ff0000", 1.0, Some(("#ff0000", [255, 0, 0], 1.0))),
        (
            "#ff0000",
            0.5,
            Some(("#ff000080", [255, 0, 0], 128.0 / 255.0)),
        ),
        (
            "#ff0000",
            0.3,
            Some(("#ff00004D", [255, 0, 0], 77.0 / 255.0)),
        ),
        ("ff0000", 0.5, Some(("#ff0000", [255, 0, 0], 1.0))),
        ("#ff0000", 0.0, Some(("#ff000000", [255, 0, 0], 0.0))),
        ("#FF00aa", 0.999, Some(("#FF00aaFF", [255, 0, 170], 1.0))),
        ("abc", 1.0, Some(("#abc", [170, 187, 204], 1.0))),
        ("#abc", 0.5, Some(("#abc", [170, 187, 204], 1.0))),
        (
            "#abcd",
            1.0,
            Some(("#abcd", [170, 187, 204], 221.0 / 255.0)),
        ),
        ("red", 1.0, None),
        ("#12345", 1.0, None),
        ("#+f+f+f", 1.0, None),
        ("#é", 1.0, None),
        ("", 1.0, None),
    ];

    fn shown(custom: &CustomColor) -> (&str, [u8; 3], f64) {
        let color = custom.color();
        (custom.label(), color.channels().map(byte), color.alpha())
    }

    #[test]
    fn a_hex_value_becomes_a_label_and_a_colour() {
        for &(value, opacity, expected) in CASES {
            let parsed = CustomColor::parse(value, opacity);
            assert_eq!(
                parsed.as_ref().map(shown),
                expected,
                "{value:?} at {opacity}"
            );
        }
    }

    #[test]
    fn it_is_stored_as_its_label_and_refuses_anything_else() {
        let custom = CustomColor::parse("#abc", 1.0).expect("a hex colour");
        let stored = serde_json::to_string(&custom).expect("stored");
        assert_eq!(stored, r##""#abc""##, "stored");
        assert_eq!(
            serde_json::from_str::<CustomColor>(&stored).ok(),
            Some(custom),
            "read"
        );
        assert!(
            serde_json::from_str::<CustomColor>(r#""red""#).is_err(),
            "not hex"
        );
    }
}
