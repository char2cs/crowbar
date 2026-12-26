use crate::session::chats::operation::OperationId;
use crate::session::chats::row_display::progress::OperationPhase;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Operation {
    pub label: String,
    pub phase: OperationPhase,
    pub id: Option<OperationId>,
    pub detail: Option<String>,
    pub dismissible: bool,
}

impl Operation {
    pub fn cancellable(&self) -> Option<OperationId> {
        let running = self.phase == OperationPhase::Running;
        self.id.clone().filter(|_| running)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn held(
        phase: OperationPhase,
        id: Option<&str>,
    ) -> Operation {
        Operation {
            label: "Import".into(),
            phase,
            id: id.map(OperationId::from),
            detail: None,
            dismissible: true,
        }
    }

    #[test]
    fn only_a_running_operation_with_an_id_can_be_cancelled() {
        let failed = OperationPhase::Failed {
            reason: "no".into(),
        };
        let cases = [
            (OperationPhase::Running, Some("op"), Some("op")),
            (OperationPhase::Running, None, None),
            (failed, Some("op"), None),
        ];
        for (phase, id, expected) in cases {
            let operation = held(phase, id);
            assert_eq!(operation.cancellable(), expected.map(OperationId::from));
        }
    }
}
