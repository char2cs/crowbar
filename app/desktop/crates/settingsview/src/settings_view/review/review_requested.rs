use settings::{Effect, RecordCommand};

const REVIEW: &str = "review";

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct ReviewRequested(pub(crate) String);

impl ReviewRequested {
    pub(crate) fn of(effect: &Effect) -> Option<Self> {
        match effect {
            Effect::Record {
                record,
                command: RecordCommand::Run { action },
                ..
            } if action == REVIEW => Some(Self(record.clone())),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn record(command: RecordCommand) -> Effect {
        Effect::Record {
            source: "extensions".to_owned(),
            record: "dw".to_owned(),
            command,
        }
    }

    fn run(action: &str) -> RecordCommand {
        RecordCommand::Run {
            action: action.to_owned(),
        }
    }

    #[test]
    fn only_the_review_action_of_a_record_asks_for_a_review() {
        let cases = [
            (
                record(run("review")),
                Some(ReviewRequested("dw".to_owned())),
            ),
            (record(run("uninstall")), None),
            (record(RecordCommand::Refresh), None),
            (Effect::Invoke("review".to_owned()), None),
        ];
        for (effect, expected) in cases {
            assert_eq!(ReviewRequested::of(&effect), expected);
        }
    }
}
