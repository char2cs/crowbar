use settings::{Effect, RecordCommand};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(in crate::phone::panel::settings) struct RecordName {
    pub(in crate::phone::panel::settings) source: String,
    pub(in crate::phone::panel::settings) record: String,
}

impl RecordName {
    pub(in crate::phone::panel::settings) fn row(&self) -> String {
        format!("{}:{}", self.source, self.record)
    }

    pub(in crate::phone::panel::settings) fn told(
        self,
        command: RecordCommand,
    ) -> Effect {
        Effect::Record {
            source: self.source,
            record: self.record,
            command,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_command_goes_to_the_record_it_names() {
        let name = RecordName {
            source: "hosts".into(),
            record: "box".into(),
        };
        let command = RecordCommand::Refresh;
        let want = Effect::Record {
            source: "hosts".into(),
            record: "box".into(),
            command: command.clone(),
        };
        assert_eq!(name.told(command), want);
    }
}
