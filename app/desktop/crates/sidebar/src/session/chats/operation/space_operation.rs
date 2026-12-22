use crate::session::chats::operation::OperationId;
use crate::session::chats::row_display::{Operation, OperationPhase};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SpaceOperation {
    pub id: OperationId,
    pub operation: Operation,
}

impl SpaceOperation {
    pub fn new(
        id: OperationId,
        label: String,
        phase: OperationPhase,
    ) -> Self {
        Self {
            id,
            operation: Operation {
                label,
                phase,
                id: None,
            },
        }
    }

    pub fn retry(&self) -> Option<OperationId> {
        matches!(self.operation.phase, OperationPhase::Failed { .. }).then(|| self.id.clone())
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
    fn only_a_failed_operation_can_be_retried_and_its_text_carries_the_reason() {
        let running = held(OperationPhase::Running);
        let failed = held(OperationPhase::Failed {
            reason: "not a repository".into(),
        });
        assert_eq!(running.retry(), None);
        assert_eq!(running.text(), "Import");
        assert_eq!(failed.retry(), Some(OperationId::from("op")));
        assert_eq!(failed.text(), "Import: not a repository");
    }
}
