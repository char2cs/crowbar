use sidebar::{Command, RowId};

use crate::extensions::declaration::modal::modal_opening::ModalOpening;

#[derive(Debug, Clone, PartialEq)]
pub struct Waiting {
    pub row: RowId,
    pub opening: ModalOpening,
}

impl Waiting {
    pub fn held_command(&self) -> Command {
        Command::RunHeldRowAction {
            row: self.row.clone(),
            extension: self.opening.extension.clone(),
            action: self.opening.action.clone(),
        }
    }

    pub(super) fn refused_for_its_reason(
        &self,
        reason: &str,
    ) -> bool {
        self.opening
            .when
            .as_deref()
            .is_some_and(|when| reason.starts_with(when))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::opening;

    #[test]
    fn only_a_refusal_that_starts_with_its_when_opens_the_modal() {
        let cases = [
            (
                Some("work-at-risk"),
                "work-at-risk: 2 uncommitted files",
                true,
            ),
            (Some("work-at-risk"), "the host is busy", false),
            (Some("work-at-risk"), "refused: work-at-risk", false),
            (None, "work-at-risk", false),
        ];
        for (when, reason, opens) in cases {
            assert_eq!(
                waiting(when).refused_for_its_reason(reason),
                opens,
                "{reason}"
            );
        }
    }

    fn waiting(when: Option<&str>) -> Waiting {
        let opening = opening(None, when);
        Waiting {
            row: RowId::from("f"),
            opening,
        }
    }
}
