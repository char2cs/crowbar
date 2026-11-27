use serde::de::IgnoredAny;
use serde::{Deserialize, Deserializer};

use crate::space_theme::custom_color::CustomColor;

#[derive(Deserialize)]
#[serde(untagged)]
pub(crate) enum StoredColor {
    Read(CustomColor),
    Unreadable(IgnoredAny),
}

impl StoredColor {
    pub(crate) fn readable<'de, D: Deserializer<'de>>(
        deserializer: D
    ) -> Result<Vec<CustomColor>, D::Error> {
        let stored = Vec::<Self>::deserialize(deserializer)?;
        Ok(stored.into_iter().filter_map(Self::color).collect())
    }

    fn color(self) -> Option<CustomColor> {
        match self {
            Self::Read(color) => Some(color),
            Self::Unreadable(_) => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_hex_colours_of_a_list_are_read() {
        let mut stored = serde_json::Deserializer::from_str(r##"["#abc",{"a":1},"abc?"]"##);
        let read = StoredColor::readable(&mut stored).expect("a list");
        let labels: Vec<&str> = read.iter().map(CustomColor::label).collect();
        assert_eq!(labels, ["#abc"], "{read:?}");
    }
}
