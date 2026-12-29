use crate::state::records::Tone;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Line {
    pub(crate) text: String,
    pub(crate) aside: Option<String>,
    pub(crate) mono: bool,
    pub(crate) tone: Tone,
    pub(crate) wrapping: bool,
}

impl Line {
    #[must_use]
    pub fn tone(&self) -> Tone {
        self.tone
    }

    #[must_use]
    pub fn text(&self) -> &str {
        &self.text
    }

    #[must_use]
    pub fn aside_text(&self) -> Option<&str> {
        self.aside.as_deref()
    }

    #[must_use]
    pub fn told(&self) -> String {
        match &self.aside {
            Some(aside) => format!("{} \u{b7} {aside}", self.text),
            None => self.text.clone(),
        }
    }

    #[must_use]
    pub fn is_mono(&self) -> bool {
        self.mono
    }

    #[must_use]
    pub fn is_wrapping(&self) -> bool {
        self.wrapping || self.aside.is_some()
    }

    pub fn plain(text: impl Into<String>) -> Self {
        Self {
            text: text.into(),
            aside: None,
            mono: false,
            tone: Tone::Neutral,
            wrapping: false,
        }
    }

    #[must_use]
    pub fn aside(
        mut self,
        aside: impl Into<String>,
    ) -> Self {
        self.aside = Some(aside.into());
        self
    }

    #[must_use]
    pub fn mono(mut self) -> Self {
        self.mono = true;
        self
    }

    #[must_use]
    pub fn wrapping(mut self) -> Self {
        self.wrapping = true;
        self
    }

    #[must_use]
    pub fn toned(
        mut self,
        tone: Tone,
    ) -> Self {
        self.tone = tone;
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn builders_change_family_and_tone() {
        let line = Line::plain("homelab:3737").mono().toned(Tone::Error);
        assert_eq!(
            (line.text.as_str(), line.mono, line.tone),
            ("homelab:3737", true, Tone::Error)
        );
        assert_eq!(Line::plain("x").tone, Tone::Neutral);
        assert!(!line.is_wrapping());
        assert!(Line::plain("x").wrapping().is_wrapping());
    }

    #[test]
    fn an_aside_is_told_after_the_text_and_leaves_the_text_alone() {
        let line = Line::plain("models, line 12: unknown field").aside("strict");
        assert_eq!(line.text(), "models, line 12: unknown field");
        assert_eq!(line.aside_text(), Some("strict"));
        assert_eq!(line.told(), "models, line 12: unknown field · strict");
        assert_eq!(Line::plain("OK").told(), "OK");
        assert!(line.is_wrapping(), "it is never cut short");
    }
}
