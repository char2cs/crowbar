/// Why the daemon stopped before it finished starting, as far as it said.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HaltReport {
    message: String,
    reason: Option<String>,
    step: Option<(u32, String)>,
    backup: Option<String>,
}

impl HaltReport {
    /// A halt that says only `message`.
    #[must_use]
    pub fn new(message: impl Into<String>) -> Self {
        Self {
            message: message.into(),
            reason: None,
            step: None,
            backup: None,
        }
    }

    /// Adds the daemon's reason code.
    #[must_use]
    pub fn because(
        mut self,
        code: &str,
    ) -> Self {
        self.reason = Some(code.to_owned());
        self
    }

    /// Adds the upgrade step the daemon stopped on.
    #[must_use]
    pub fn at_step(
        mut self,
        number: u32,
        name: impl Into<String>,
    ) -> Self {
        self.step = Some((number, name.into()));
        self
    }

    /// Adds where the data from before the upgrade is kept.
    #[must_use]
    pub fn backed_up_to(
        mut self,
        path: impl Into<String>,
    ) -> Self {
        self.backup = Some(path.into());
        self
    }

    pub(crate) fn message(&self) -> &str {
        &self.message
    }

    pub(crate) fn reason(&self) -> Option<&str> {
        self.reason.as_deref()
    }

    pub(crate) fn step_number(&self) -> Option<u32> {
        self.step.as_ref().map(|(number, _)| *number)
    }

    pub(crate) fn step_name(&self) -> Option<&str> {
        self.step.as_ref().map(|(_, name)| name.as_str())
    }

    pub(crate) fn backup(&self) -> Option<&str> {
        self.backup.as_deref()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_report_keeps_only_what_it_was_told() {
        let bare = HaltReport::new("full");
        assert_eq!(bare.message(), "full");
        let unsaid = (bare.reason(), bare.step_number(), bare.step_name());
        assert_eq!((unsaid, bare.backup()), ((None, None, None), None));
        let told = bare
            .because("io_failed")
            .at_step(6, "chat-ledger")
            .backed_up_to("/b");
        let said = (told.reason(), told.step_number(), told.step_name());
        assert_eq!(said, (Some("io_failed"), Some(6), Some("chat-ledger")));
        assert_eq!(told.backup(), Some("/b"));
    }
}
