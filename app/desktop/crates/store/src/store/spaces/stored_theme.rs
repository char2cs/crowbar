use gradient::SpaceTheme;
use sidebar::{Error, ProjectId};
use tracing::warn;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StoredTheme {
    space: ProjectId,
    text: Option<String>,
}

impl StoredTheme {
    pub fn new(
        space: ProjectId,
        text: Option<String>,
    ) -> Self {
        Self { space, text }
    }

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
                warn!(space = self.space.as_str(), %error, "the theme of a space is unreadable; using the default");
                SpaceTheme::default()
            },
        }
    }
}

pub fn theme_text(theme: &SpaceTheme) -> Result<String, Error> {
    serde_json::to_string(theme).map_err(|error| Error::Refused {
        reason: error.to_string(),
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    fn read(text: Option<&str>) -> SpaceTheme {
        StoredTheme::new(ProjectId::from("a"), text.map(str::to_owned)).read()
    }

    #[test]
    fn a_saved_theme_reads_back_and_what_cannot_be_read_is_the_default() {
        let mut faint = SpaceTheme::default();
        faint.set_opacity(0.6);
        let saved = theme_text(&faint).expect("text");
        let cases = [
            (None, SpaceTheme::default()),
            (Some("{not json"), SpaceTheme::default()),
            (Some("{}"), SpaceTheme::default()),
            (Some(saved.as_str()), faint),
        ];
        for (text, wanted) in cases {
            assert_eq!(read(text), wanted, "{text:?}");
        }
    }

    #[test]
    fn a_theme_comes_back_sanitised() {
        let dot = r#"{"at":{"x":1.0,"y":2.0},"color":[1,2,3]}"#;
        let stored =
            format!(r#"{{"field":{{"dots":[{dot},{dot},{dot},{dot},{dot}]}},"opacity":9.0}}"#);
        let theme = read(Some(&stored));
        assert_eq!(theme.field().dots().len(), 3, "{theme:?}");
        assert!((theme.opacity() - 0.8).abs() < 1e-9, "{theme:?}");
    }
}
