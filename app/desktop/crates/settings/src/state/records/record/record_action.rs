use crate::schema::Confirm;

#[derive(Debug, Clone, PartialEq)]
pub struct RecordAction {
    pub(crate) id: String,
    pub(crate) label: Option<String>,
    pub(crate) icon: Option<String>,
    pub(crate) tooltip: String,
    pub(crate) confirm: Option<Confirm>,
    pub(crate) disabled: Option<String>,
}

impl RecordAction {
    #[must_use]
    pub fn label(&self) -> Option<&str> {
        self.label.as_deref()
    }

    #[must_use]
    pub fn name(&self) -> &str {
        self.label().unwrap_or(&self.tooltip)
    }

    #[must_use]
    pub fn id(&self) -> &str {
        &self.id
    }

    #[must_use]
    pub fn icon(&self) -> Option<&str> {
        self.icon.as_deref()
    }

    pub fn text(
        id: impl Into<String>,
        label: impl Into<String>,
    ) -> Self {
        let label = label.into();
        Self {
            id: id.into(),
            tooltip: label.clone(),
            label: Some(label),
            icon: None,
            confirm: None,
            disabled: None,
        }
    }

    pub fn new(
        id: impl Into<String>,
        icon: impl Into<String>,
        tooltip: impl Into<String>,
    ) -> Self {
        Self {
            id: id.into(),
            label: None,
            icon: Some(icon.into()),
            tooltip: tooltip.into(),
            confirm: None,
            disabled: None,
        }
    }

    #[must_use]
    pub fn labelled(
        mut self,
        label: impl Into<String>,
    ) -> Self {
        self.label = Some(label.into());
        self
    }

    #[must_use]
    pub fn disabled_because(
        mut self,
        reason: impl Into<String>,
    ) -> Self {
        self.disabled = Some(reason.into());
        self
    }

    #[must_use]
    pub fn disabled_reason(&self) -> Option<&str> {
        self.disabled.as_deref()
    }

    #[must_use]
    pub fn confirmation(&self) -> Option<&Confirm> {
        self.confirm.as_ref()
    }

    #[must_use]
    pub fn confirm(
        mut self,
        confirm: Confirm,
    ) -> Self {
        self.confirm = Some(confirm);
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn builders_add_label_and_confirmation() {
        let action = RecordAction::new("kill", "skull", "Kill the agent")
            .labelled("Kill")
            .confirm(Confirm::new("Kill?", "Ends it.", "Kill"));
        assert_eq!(action.name(), "Kill");
        assert_eq!(RecordAction::new("kill", "skull", "End").name(), "End");
        assert!(action.confirm.is_some());
        assert_eq!(action.disabled_reason(), None);
        assert_eq!((action.id(), action.icon()), ("kill", Some("skull")));
        let waiting = action.disabled_because("Turn it off first");
        assert_eq!(waiting.disabled_reason(), Some("Turn it off first"));
    }

    #[test]
    fn a_text_action_is_its_label_alone() {
        let action = RecordAction::text("remove", "Remove");
        assert_eq!(
            (action.id(), action.label(), action.icon()),
            ("remove", Some("Remove"), None)
        );
    }
}
