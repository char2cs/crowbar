use crate::report::{HaltReason, Input};

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub(crate) enum Stage {
    #[default]
    Starting,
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
            (Self::Halted { .. }, Input::Restarted) => Some(Self::Starting),
            (Self::Starting, Input::Ready) => Some(Self::Running),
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
