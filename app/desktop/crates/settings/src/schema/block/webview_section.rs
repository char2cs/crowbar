#[derive(Debug, Clone, PartialEq, Eq)]
pub struct WebviewSection {
    extension: String,
    name: String,
    entry: String,
}

impl WebviewSection {
    #[must_use]
    pub fn extension(&self) -> &str {
        &self.extension
    }

    #[must_use]
    pub fn name(&self) -> &str {
        &self.name
    }

    #[must_use]
    pub fn entry(&self) -> &str {
        &self.entry
    }

    pub(crate) fn new(
        extension: impl Into<String>,
        name: impl Into<String>,
        entry: impl Into<String>,
    ) -> Self {
        Self {
            extension: extension.into(),
            name: name.into(),
            entry: entry.into(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_the_extension_its_name_and_the_page_entry() {
        let section = WebviewSection::new("dw", "Workflows", "ui/index.html#settings");
        assert_eq!(
            (section.extension(), section.name(), section.entry()),
            ("dw", "Workflows", "ui/index.html#settings")
        );
    }
}
