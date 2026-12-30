use settings::{EXTENSION_RECORDS, Effect, RecordCommand, ReviewPurpose};

const ENABLED_FLAG: &str = "enabled";
const REVIEW_ACTION: &str = "review";

#[derive(Debug, Clone, PartialEq, Eq)]
pub(super) struct DialogRequested {
    pub(super) extension: String,
    pub(super) purpose: ReviewPurpose,
}

impl DialogRequested {
    pub(super) fn of(effect: &Effect) -> Option<Self> {
        let Effect::Record {
            source,
            record,
            command,
        } = effect
        else {
            return None;
        };
        let purpose = match command {
            RecordCommand::SetFlag { flag, on: true }
                if source == EXTENSION_RECORDS && flag == ENABLED_FLAG =>
            {
                ReviewPurpose::TurnOn
            },
            RecordCommand::Run { action } if action == REVIEW_ACTION => ReviewPurpose::Update,
            _ => return None,
        };
        Some(Self {
            extension: record.clone(),
            purpose,
        })
    }
}

#[cfg(test)]
mod tests {
    use settings::RecordFlag;

    use super::*;

    fn record(
        source: &str,
        command: RecordCommand,
    ) -> Effect {
        Effect::Record {
            source: source.to_owned(),
            record: "dw".to_owned(),
            command,
        }
    }

    fn run(action: &str) -> Effect {
        let action = action.to_owned();
        record(EXTENSION_RECORDS, RecordCommand::Run { action })
    }

    fn switched(
        source: &str,
        state: &RecordFlag,
    ) -> Effect {
        let command = RecordCommand::SetFlag {
            flag: state.id().to_owned(),
            on: state.is_on(),
        };
        record(source, command)
    }

    #[test]
    fn only_switching_an_extension_on_and_the_actions_that_open_a_dialog_ask_for_one() {
        let asked = |purpose| DialogRequested {
            extension: "dw".to_owned(),
            purpose,
        };
        let turn_on = asked(ReviewPurpose::TurnOn);
        let off = RecordFlag::new("enabled", "Enabled");
        let on = off.clone().on();
        let update = asked(ReviewPurpose::Update);
        let cases = [
            (switched(EXTENSION_RECORDS, &on), Some(turn_on)),
            (switched(EXTENSION_RECORDS, &off), None),
            (switched(settings::AGENT_RECORDS, &on), None),
            (run("review"), Some(update)),
            (run("turn-on"), None),
            (run("uninstall"), None),
            (record(EXTENSION_RECORDS, RecordCommand::Refresh), None),
            (Effect::Invoke("review".to_owned()), None),
        ];
        for (effect, wanted) in cases {
            assert_eq!(DialogRequested::of(&effect), wanted, "{effect:?}");
        }
    }
}
