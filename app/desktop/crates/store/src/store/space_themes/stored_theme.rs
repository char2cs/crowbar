use gradient::SpaceTheme;
use tracing::warn;

/// A theme as saved, so a caller can tell a change without parsing it.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StoredTheme {
    space: String,
    text: Option<String>,
}

impl StoredTheme {
    pub(super) fn new(
        space: String,
        text: Option<String>,
    ) -> Self {
        Self { space, text }
    }

    /// The saved theme, or the default when none is readable.
    pub fn read(&self) -> SpaceTheme {
        self.text
            .as_deref()
            .map_or_else(SpaceTheme::default, |text| self.parse(text))
    }

    fn parse(
        &self,
        text: &str,
    ) -> SpaceTheme {
        match serde_json::from_str::<SpaceTheme>(text) {
            Ok(theme) => theme.sanitized(),
            Err(error) => {
                warn!(space = self.space, %error, "stored space theme is unreadable; using the default");
                SpaceTheme::default()
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_saved_text_reads_as_anything_but_the_default() {
        let mut faint = SpaceTheme::default();
        faint.set_opacity(0.6);
        let saved = serde_json::to_string(&faint).expect("text");
        let cases = [
            (None, SpaceTheme::default()),
            (Some("{not json".to_owned()), SpaceTheme::default()),
            (Some(saved), faint),
        ];
        for (text, read) in cases {
            let stored = StoredTheme::new("a".to_owned(), text.clone());
            assert_eq!(stored.read(), read, "{text:?}");
        }
    }
}
