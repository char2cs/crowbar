use std::fmt;

const EXTENSIONS: &str = "extensions";
const EXTENSION_PREFIX: &str = "extension-";

#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub struct PageId(String);

impl PageId {
    pub fn new(id: impl Into<String>) -> Self {
        Self(id.into())
    }

    pub fn as_str(&self) -> &str {
        &self.0
    }

    pub(crate) fn extensions() -> Self {
        Self::new(EXTENSIONS)
    }

    pub(crate) fn parent(&self) -> Option<Self> {
        self.extension().map(|_| Self::extensions())
    }

    #[must_use]
    pub fn of_extension(extension: &str) -> Self {
        Self(format!("{EXTENSION_PREFIX}{extension}"))
    }

    #[must_use]
    pub fn extension(&self) -> Option<&str> {
        self.0.strip_prefix(EXTENSION_PREFIX)
    }
}

impl From<&str> for PageId {
    fn from(id: &str) -> Self {
        Self::new(id)
    }
}

impl fmt::Display for PageId {
    fn fmt(
        &self,
        formatter: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        formatter.write_str(&self.0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn round_trips_its_text() {
        let id = PageId::from("keybindings");
        assert_eq!(
            (id.as_str(), id.to_string()),
            ("keybindings", "keybindings".to_owned())
        );
    }

    #[test]
    fn only_the_page_of_an_extension_names_one() {
        let page = PageId::of_extension("git");
        assert_eq!(page, PageId::from("extension-git"));
        assert_eq!(page.extension(), Some("git"));
        assert_eq!(PageId::from("extensions").extension(), None);
        assert_eq!(page.parent(), Some(PageId::extensions()));
        assert_eq!(PageId::extensions().parent(), None);
    }
}
