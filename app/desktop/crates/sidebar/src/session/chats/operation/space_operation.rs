use crate::session::chats::operation::OperationId;
use crate::session::chats::row_display::{Operation, OperationPhase};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SpaceOperation {
    pub id: OperationId,
    pub operation: Operation,
    pub retryable: bool,
}

impl SpaceOperation {
    pub fn new(
        id: OperationId,
        label: String,
        phase: OperationPhase,
    ) -> Self {
        let operation = Operation {
            label,
            phase,
            id: None,
            detail: None,
            dismissible: true,
        };
        Self {
            id,
            operation,
            retryable: true,
        }
    }

    #[must_use]
    pub fn without_retry(mut self) -> Self {
        self.retryable = false;
        self
    }

    pub fn failed(&self) -> Option<OperationId> {
        matches!(self.operation.phase, OperationPhase::Failed { .. }).then(|| self.id.clone())
    }

    pub fn retry(&self) -> Option<OperationId> {
        self.failed().filter(|_| self.retryable)
    }

    pub fn cancel(&self) -> Option<OperationId> {
        self.operation.cancellable()
    }

    pub fn text(&self) -> String {
        match &self.operation.phase {
            OperationPhase::Running => self.operation.label.clone(),
            OperationPhase::Failed { reason } => format!("{}: {reason}", self.operation.label),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn held(phase: OperationPhase) -> SpaceOperation {
        SpaceOperation::new(OperationId::from("op"), "Import".into(), phase)
    }

    #[test]
    fn a_running_operation_is_cancelled_by_the_daemons_id_for_it() {
        let mut shown = held(OperationPhase::Running);
        assert_eq!(shown.cancel(), None);
        shown.operation.id = Some(OperationId::from("op"));
        assert_eq!(shown.cancel(), Some(OperationId::from("op")));
    }

    #[test]
    fn only_a_failed_operation_can_be_retried_and_its_text_carries_the_reason() {
        let running = held(OperationPhase::Running);
        let failed = held(OperationPhase::Failed {
            reason: "not a repository".into(),
        });
        assert_eq!(running.retry(), None);
        assert_eq!(running.text(), "Import");
        assert_eq!(failed.retry(), Some(OperationId::from("op")));
        assert_eq!(failed.text(), "Import: not a repository");
        let refused = failed.without_retry();
        assert_eq!(
            (refused.retry(), refused.failed()),
            (None, Some(OperationId::from("op")))
        );
    }
}
