use crate::host_contract::report::{HaltReport, Input, MigrationStep, Outage};

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub(crate) enum Stage {
    #[default]
    Starting,
    Upgrading(MigrationStep),
    Halted {
        report: HaltReport,
        reached: Option<MigrationStep>,
    },
    Running,
}

impl Stage {
    fn halted(
        &self,
        report: HaltReport,
    ) -> Self {
        let seen = match self {
            Self::Upgrading(step) => Some(step),
            Self::Halted { reached, .. } => reached.as_ref(),
            Self::Starting | Self::Running => None,
        };
        let stopped = seen.filter(|step| report.step_number() == Some(step.number()));
        Self::Halted {
            reached: stopped.cloned(),
            report,
        }
    }

    pub(crate) fn after(
        &self,
        input: Input,
    ) -> Option<Self> {
        match (self, input) {
            (_, Input::Halted(report)) => Some(self.halted(report)),
            (Self::Halted { .. }, input) => {
                matches!(input, Input::Restarted).then_some(Self::Starting)
            },
            (_, Input::Migrating { step }) => step.map(Self::Upgrading),
            (Self::Upgrading(_), Input::Restarted | Input::Unavailable(Outage::GaveUp { .. })) => {
                Some(Self::Starting)
            },
            (Self::Starting | Self::Upgrading(_), Input::Ready) => Some(Self::Running),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn halted() -> Stage {
        Stage::Halted {
            report: HaltReport::new("disk full"),
            reached: None,
        }
    }

    #[test]
    fn a_halt_keeps_the_step_it_stopped_on_only_if_that_step_was_seen() {
        let step = MigrationStep::new(6, "chat-ledger", 2, 5);
        let report = |number| HaltReport::new("full").at_step(number, "chat-ledger");
        let halted = |number, reached| Stage::Halted {
            report: report(number),
            reached,
        };
        let upgrading = Stage::Upgrading(step.clone());
        let cases = [
            (upgrading.clone(), 6, Some(step.clone())),
            (upgrading, 7, None),
            (halted(6, Some(step.clone())), 6, Some(step.clone())),
            (Stage::Starting, 6, None),
            (Stage::Running, 6, None),
        ];
        for (stage, number, reached) in cases {
            let next = stage.after(Input::Halted(report(number)));
            assert_eq!(next, Some(halted(number, reached)), "{stage:?} {number}");
        }
    }

    #[test]
    fn a_reported_step_enters_and_moves_the_upgrade() {
        let step = |index| MigrationStep::new(index, "index chats", index, 5);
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
    fn only_a_give_up_takes_the_upgrade_off_the_screen() {
        let upgrading = || Stage::Upgrading(MigrationStep::new(2, "index chats", 2, 5));
        let gave_up = Input::Unavailable(Outage::GaveUp { report: "r".into() });
        let cases = [
            (upgrading(), gave_up.clone(), Some(Stage::Starting)),
            (upgrading(), Input::Unavailable(Outage::Unresponsive), None),
            (Stage::Starting, gave_up.clone(), None),
            (Stage::Running, gave_up.clone(), None),
            (halted(), gave_up, None),
        ];
        for (stage, input, next) in cases {
            assert_eq!(stage.after(input.clone()), next, "{stage:?} {input:?}");
        }
    }

    #[test]
    fn only_a_halt_a_restart_and_readiness_change_the_stage() {
        let failure = Input::Halted(HaltReport::new("disk full"));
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
