use settings::{EXTENSION_RECORDS, Effect, RecordCommand, ReviewPurpose};

const ENABLED_FLAG: &str = "enabled";
const PERMISSIONS_ACTION: &str = "permissions";
const REVIEW_ACTION: &str = "review";

#[derive(Debug, Clone, PartialEq, Eq)]
pub(super) enum DialogRequested {
    Permissions(String),
    Review(String, ReviewPurpose),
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
        match command {
            RecordCommand::SetFlag { flag, on: true }
                if source == EXTENSION_RECORDS && flag == ENABLED_FLAG =>
            {
                Some(Self::Review(record.clone(), ReviewPurpose::TurnOn))
            },
            RecordCommand::Run { action } if action == PERMISSIONS_ACTION => {
                Some(Self::Permissions(record.clone()))
            },
            RecordCommand::Run { action } if action == REVIEW_ACTION => {
                Some(Self::Review(record.clone(), ReviewPurpose::Update))
            },
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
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

    fn flag(
        source: &str,
        on: bool,
    ) -> Effect {
        let flag = "enabled".to_owned();
        record(source, RecordCommand::SetFlag { flag, on })
    }

    #[test]
    fn only_switching_an_extension_on_and_the_actions_that_open_a_dialog_ask_for_one() {
        let dw = || "dw".to_owned();
        let turn_on = DialogRequested::Review(dw(), ReviewPurpose::TurnOn);
        let update = DialogRequested::Review(dw(), ReviewPurpose::Update);
        let cases = [
            (flag(EXTENSION_RECORDS, true), Some(turn_on)),
            (flag(EXTENSION_RECORDS, false), None),
            (flag(settings::AGENT_RECORDS, true), None),
            (run("review"), Some(update)),
            (run("permissions"), Some(DialogRequested::Permissions(dw()))),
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
