#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RecordFlag {
    pub(crate) id: String,
    pub(crate) label: String,
    pub(crate) on: bool,
}

impl RecordFlag {
    #[must_use]
    pub fn label(&self) -> &str {
        &self.label
    }

    #[must_use]
    pub fn is_on(&self) -> bool {
        self.on
    }

    #[must_use]
    pub fn id(&self) -> &str {
        &self.id
    }

    pub fn new(
        id: impl Into<String>,
        label: impl Into<String>,
    ) -> Self {
        Self {
            id: id.into(),
            label: label.into(),
            on: false,
        }
    }

    #[must_use]
    pub fn on(mut self) -> Self {
        self.on = true;
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn keeps_its_fields() {
        let flag = RecordFlag::new("enabled", "Enable Claude Code").on();
        assert_eq!(
            (flag.id.as_str(), flag.label.as_str(), flag.on),
            ("enabled", "Enable Claude Code", true)
        );
    }
}
