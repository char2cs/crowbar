use crate::state::Effect;
use crate::state::records::RecordCommand;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DialogRequested {
    Permissions(String),
    Review(String),
}

impl DialogRequested {
    #[must_use]
    pub fn of(effect: &Effect) -> Option<Self> {
        let Effect::Record {
            record,
            command: RecordCommand::Run { action },
            ..
        } = effect
        else {
            return None;
        };
        match action.as_str() {
            "permissions" => Some(Self::Permissions(record.clone())),
            "review" => Some(Self::Review(record.clone())),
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

    fn run(action: &str) -> Effect {
        let action = action.to_owned();
        record(RecordCommand::Run { action })
    }

    #[test]
    fn only_the_actions_that_open_a_dialog_ask_for_one() {
        let dw = || "dw".to_owned();
        let cases = [
            (run("review"), Some(DialogRequested::Review(dw()))),
            (run("permissions"), Some(DialogRequested::Permissions(dw()))),
            (run("uninstall"), None),
            (record(RecordCommand::Refresh), None),
            (Effect::Invoke("review".to_owned()), None),
        ];
        for (effect, wanted) in cases {
            assert_eq!(DialogRequested::of(&effect), wanted);
        }
    }
}
