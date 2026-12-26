#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct DocumentText {
    pub text: String,
    pub version: Option<String>,
}

impl From<String> for DocumentText {
    fn from(text: String) -> Self {
        Self {
            text,
            version: None,
        }
    }
}

impl From<&str> for DocumentText {
    fn from(text: &str) -> Self {
        Self::from(text.to_owned())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn plain_text_names_no_version() {
        let text = DocumentText::from("a");
        assert_eq!((text.text.as_str(), text.version), ("a", None));
    }
}
