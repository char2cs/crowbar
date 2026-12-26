pub(crate) mod agent;
pub(crate) mod execution;
mod icon;
pub(crate) mod mutation;
pub(crate) mod row_action;

pub(crate) use agent::running;
pub(crate) use execution::outcome::failure_title::failure_title;

use daemonapi::Call;
use sidebar::RowId;

use crate::model::live::Intent;
use crate::model::live::Origin;
use crate::model::live::PendingRow;
use crate::model::live::Surface;
use crate::model::sidebar::plan::execution::outcome::after::After;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct Plan {
    pub(crate) host: String,
    pub(crate) calls: Vec<Call>,
    pub(crate) pending: Option<PendingRow>,
    pub(crate) after: After,
    pub(crate) dropping: Option<String>,
    pub(crate) needs_provider: bool,
    pub(crate) landing: Surface,
    pub(crate) marking: Option<sidebar::IconTarget>,
    pub(crate) adding: Option<String>,
    pub(crate) removal: Option<RowId>,
    pub(crate) failure: Option<String>,
    pub(crate) alerting: Option<String>,
    pub(crate) intent: Option<Intent>,
}

impl Plan {
    pub(crate) fn of(
        host: &str,
        calls: Vec<Call>,
    ) -> Self {
        Self {
            host: host.to_owned(),
            calls,
            pending: None,
            after: After::Nothing,
            dropping: None,
            needs_provider: false,
            landing: Surface::Default,
            marking: None,
            adding: None,
            removal: None,
            failure: None,
            alerting: None,
            intent: None,
        }
    }

    #[must_use]
    pub(crate) fn intending(
        mut self,
        intent: Intent,
    ) -> Self {
        self.intent = Some(intent);
        self
    }

    #[must_use]
    pub(crate) fn showing(
        mut self,
        row: PendingRow,
    ) -> Self {
        self.pending = Some(row);
        self
    }

    #[must_use]
    pub(crate) fn then(
        mut self,
        after: After,
    ) -> Self {
        self.after = after;
        self
    }

    #[must_use]
    pub(crate) fn asked_from(
        mut self,
        origin: Origin,
    ) -> Self {
        self.after = self.after.asked_from(origin);
        self
    }

    #[must_use]
    pub(crate) fn removing(
        mut self,
        removal: RowId,
    ) -> Self {
        self.removal = Some(removal);
        self
    }

    #[must_use]
    pub(crate) fn marking(
        mut self,
        target: sidebar::IconTarget,
    ) -> Self {
        self.marking = Some(target);
        self
    }

    #[must_use]
    pub(crate) fn adding(
        mut self,
        folder: &str,
    ) -> Self {
        self.adding = Some(folder.to_owned());
        self
    }

    #[must_use]
    pub(crate) fn landing_on(
        mut self,
        landing: Surface,
    ) -> Self {
        self.landing = landing;
        self
    }

    #[must_use]
    pub(crate) fn with_provider(mut self) -> Self {
        self.needs_provider = true;
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use daemonapi::Call;

    use crate::model::live::PendingRow;

    #[test]
    fn builders_add_the_row_the_follow_up_and_the_provider_need() {
        let row = PendingRow {
            id: "n".into(),
            label: "New".into(),
            project: "p".into(),
            parent: String::new(),
            failure: None,
            operation: None,
        };
        let plan = Plan::of("local", vec![Call::get("/v1/x")])
            .showing(row)
            .then(After::open_chat("n", "p"))
            .with_provider();
        assert_eq!(plan.host, "local");
        assert_eq!(plan.after, After::open_chat("n", "p"));
        assert!(plan.needs_provider);
        assert_eq!(plan.pending.map(|row| row.id), Some("n".to_owned()));
        assert!(plan.dropping.is_none());
    }
}
