use crate::model::sidebar::plan::Plan;

impl Plan {
    #[must_use]
    pub(crate) fn failing_as(
        mut self,
        title: Option<String>,
    ) -> Self {
        self.failure = title;
        self
    }

    #[must_use]
    pub(crate) fn alerting(
        mut self,
        lead: String,
    ) -> Self {
        self.alerting = Some(lead);
        self
    }
}

#[cfg(test)]
mod tests {
    use crate::model::sidebar::plan::Plan;

    #[test]
    fn a_failure_is_titled_and_alerted_as_asked() {
        let plan = Plan::of("local", Vec::new())
            .failing_as(Some("Move Failed".into()))
            .alerting("Failed to move a.rs".into());
        assert_eq!(plan.failure.as_deref(), Some("Move Failed"));
        assert_eq!(plan.alerting.as_deref(), Some("Failed to move a.rs"));
    }
}
