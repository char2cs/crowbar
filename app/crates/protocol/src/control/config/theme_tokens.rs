use std::collections::BTreeMap;

use serde::{Deserialize, Deserializer, Serialize};

use crate::error::{Error, Result};
use crate::identity::string_id::check_text;

const MAX_THEME_TOKENS: usize = 256;

const MAX_VALUE_BYTES: usize = 128;

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize)]
#[serde(transparent)]
pub struct ThemeTokens(BTreeMap<String, String>);

impl ThemeTokens {
    pub fn with(
        mut self,
        name: impl Into<String>,
        value: impl Into<String>,
    ) -> Result<Self> {
        let (name, value) = (name.into(), value.into());
        check_text("theme token name", &name, |c| {
            c.is_ascii_lowercase() || c.is_ascii_digit() || matches!(c, '-' | '.')
        })?;
        check_value(&value)?;
        if self.0.len() >= MAX_THEME_TOKENS && !self.0.contains_key(&name) {
            return Err(Error::too_many_entries("theme", MAX_THEME_TOKENS));
        }
        self.0.insert(name, value);
        Ok(self)
    }

    #[must_use]
    pub fn get(
        &self,
        name: &str,
    ) -> Option<&str> {
        self.0.get(name).map(String::as_str)
    }

    #[must_use]
    pub fn len(&self) -> usize {
        self.0.len()
    }

    #[must_use]
    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }
}

fn check_value(value: &str) -> Result<()> {
    if value.len() > MAX_VALUE_BYTES {
        return Err(Error::too_long("theme token value", MAX_VALUE_BYTES));
    }
    match value.chars().find(|c| c.is_control()) {
        Some(found) => Err(Error::InvalidIdCharacter {
            kind: "theme token value",
            found,
        }),
        None => Ok(()),
    }
}

impl<'de> Deserialize<'de> for ThemeTokens {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> std::result::Result<Self, D::Error> {
        BTreeMap::<String, String>::deserialize(deserializer)?
            .into_iter()
            .try_fold(Self::default(), |tokens, (name, value)| {
                tokens.with(name, value)
            })
            .map_err(serde::de::Error::custom)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn builds_serializes_and_looks_up_tokens() {
        let tokens = ThemeTokens::default()
            .with("color-bg", "#1a1b1e")
            .unwrap()
            .with("radius.sm", "6px")
            .unwrap();
        assert_eq!(
            serde_json::to_string(&tokens).unwrap(),
            r##"{"color-bg":"#1a1b1e","radius.sm":"6px"}"##,
            "shape"
        );
        assert_eq!(tokens.get("radius.sm"), Some("6px"), "lookup");
        assert_eq!((tokens.len(), tokens.is_empty()), (2, false), "size");
        assert!(ThemeTokens::default().is_empty(), "empty");
    }

    #[test]
    fn names_values_and_count_are_bounded_also_on_the_wire() {
        for (name, value) in [
            ("", "v"),
            ("Bad", "v"),
            ("a b", "v"),
            ("a", "x\ny"),
            ("a", "x".repeat(129).as_str()),
        ] {
            assert!(
                ThemeTokens::default().with(name, value).is_err(),
                "{name:?}={value:?}"
            );
        }
        let wire: serde_json::Map<String, serde_json::Value> = (0..=MAX_THEME_TOKENS)
            .map(|index| (format!("t{index}"), "v".into()))
            .collect();
        assert!(
            serde_json::from_value::<ThemeTokens>(wire.into()).is_err(),
            "too many on the wire"
        );
        assert!(
            serde_json::from_str::<ThemeTokens>(r#"{"A":"v"}"#).is_err(),
            "bad name on the wire"
        );
    }
}
