use crate::report::{HaltReason, Input, MigrationStep};

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub(crate) enum Stage {
    #[default]
    Starting,
    Upgrading(MigrationStep),
    Halted {
        reason: HaltReason,
        message: String,
    },
    Running,
}

impl Stage {
    pub(crate) fn after(
        &self,
        input: Input,
    ) -> Option<Self> {
        match (self, input) {
            (_, Input::Halted { reason, message }) => Some(Self::Halted {
                reason: HaltReason::from_code(reason.as_deref()),
                message,
            }),
            (Self::Halted { .. }, input) => {
                matches!(input, Input::Restarted).then_some(Self::Starting)
            },
            (_, Input::Migrating { step }) => step.map(Self::Upgrading),
            (Self::Upgrading(_), Input::Restarted) => Some(Self::Starting),
            (Self::Starting | Self::Upgrading(_), Input::Ready) => Some(Self::Running),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::report::Outage;

    fn halted() -> Stage {
        Stage::Halted {
            reason: HaltReason::from_code(None),
            message: "disk full".to_owned(),
        }
    }

    #[test]
    fn a_reported_step_enters_and_moves_the_upgrade() {
        let step = |index| MigrationStep::new("index chats", index, 5);
        let migrating = |index| Input::Migrating {
            step: Some(step(index)),
        };
        let upgrading = || Stage::Upgrading(step(2));
        let unstepped = Input::Migrating { step: None };
        let cases = [
            (Stage::Starting, migrating(2), Some(upgrading())),
            (Stage::Running, migrating(2), Some(upgrading())),
            (upgrading(), migrating(3), Some(Stage::Upgrading(step(3)))),
            (Stage::Starting, unstepped.clone(), None),
            (upgrading(), unstepped, None),
            (upgrading(), Input::Starting, None),
            (upgrading(), Input::Restarted, Some(Stage::Starting)),
            (upgrading(), Input::Ready, Some(Stage::Running)),
            (halted(), migrating(2), None),
        ];
        for (stage, input, next) in cases {
            assert_eq!(stage.after(input.clone()), next, "{stage:?} {input:?}");
        }
    }

    #[test]
    fn only_a_halt_a_restart_and_readiness_change_the_stage() {
        let failure = Input::Halted {
            reason: None,
            message: "disk full".to_owned(),
        };
        let cases = [
            (Stage::Starting, Input::Ready, Some(Stage::Running)),
            (Stage::Starting, Input::Restarted, None),
            (Stage::Starting, failure.clone(), Some(halted())),
            (Stage::Running, failure, Some(halted())),
            (Stage::Running, Input::Restarted, None),
            (Stage::Running, Input::Starting, None),
            (Stage::Running, Input::Unavailable(Outage::Stopped), None),
            (halted(), Input::Ready, None),
            (halted(), Input::Restarted, Some(Stage::Starting)),
        ];
        for (stage, input, next) in cases {
            assert_eq!(stage.after(input.clone()), next, "{stage:?} {input:?}");
        }
    }
}
