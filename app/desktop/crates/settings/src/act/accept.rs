use crate::schema::catalog::EXTENSION_RECORDS;
use crate::state::Effect;
use crate::state::records::RecordCommand;
use crate::state::records::Review;
use crate::state::records::ReviewPurpose;

const ENABLED_FLAG: &str = "enabled";
const ACCEPT_ACTION: &str = "accept";

impl Review {
    #[must_use]
    pub fn accepted(
        &self,
        extension: &str,
    ) -> Effect {
        let command = match self.purpose {
            ReviewPurpose::TurnOn => RecordCommand::SetFlag {
                flag: ENABLED_FLAG.to_owned(),
                on: true,
            },
            ReviewPurpose::Update => RecordCommand::Run {
                action: ACCEPT_ACTION.to_owned(),
            },
        };
        Effect::Record {
            source: EXTENSION_RECORDS.to_owned(),
            record: extension.to_owned(),
            command,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn review(purpose: ReviewPurpose) -> Review {
        let text = str::to_owned;
        Review {
            purpose,
            name: text("Workflows"),
            version: text("1"),
            author: text("Ada"),
            host: None,
            adds: Vec::new(),
            asks: Vec::new(),
            tools: Vec::new(),
            commands: Vec::new(),
        }
    }

    fn record(command: RecordCommand) -> Effect {
        Effect::Record {
            source: EXTENSION_RECORDS.to_owned(),
            record: "dw".to_owned(),
            command,
        }
    }

    #[test]
    fn a_review_turns_the_extension_on_or_takes_the_update() {
        let on = RecordCommand::SetFlag {
            flag: "enabled".to_owned(),
            on: true,
        };
        let accept = RecordCommand::Run {
            action: "accept".to_owned(),
        };
        for (purpose, command) in [(ReviewPurpose::TurnOn, on), (ReviewPurpose::Update, accept)] {
            assert_eq!(review(purpose).accepted("dw"), record(command));
        }
    }
}
