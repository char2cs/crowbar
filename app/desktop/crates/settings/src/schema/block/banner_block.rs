#[derive(Debug, Clone, PartialEq, Eq)]
pub struct BannerBlock {
    pub(crate) source: String,
}

impl BannerBlock {
    #[must_use]
    pub fn source(&self) -> &str {
        &self.source
    }

    pub(crate) fn new(source: impl Into<String>) -> Self {
        Self {
            source: source.into(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_the_list_that_feeds_it() {
        assert_eq!(
            BannerBlock::new("extensions-safe-mode").source(),
            "extensions-safe-mode"
        );
    }
}
