use settings::{Effect, RecordCommand};

const PERMISSIONS: &str = "permissions";

#[derive(Debug, Clone, PartialEq, Eq)]
pub(super) struct PermissionsRequested(pub(super) String);

impl PermissionsRequested {
    pub(super) fn of(effect: &Effect) -> Option<Self> {
        match effect {
            Effect::Record {
                record,
                command: RecordCommand::Run { action },
                ..
            } if action == PERMISSIONS => Some(Self(record.clone())),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn run(action: &str) -> Effect {
        let action = action.to_owned();
        Effect::Record {
            source: "extension-approval:dw".to_owned(),
            record: "dw".to_owned(),
            command: RecordCommand::Run { action },
        }
    }

    #[test]
    fn only_the_permissions_action_of_a_record_asks_for_the_sheet() {
        let wanted = Some(PermissionsRequested("dw".to_owned()));
        assert_eq!(PermissionsRequested::of(&run("permissions")), wanted);
        assert_eq!(PermissionsRequested::of(&run("revoke")), None);
        let invoked = Effect::Invoke("permissions".to_owned());
        assert_eq!(PermissionsRequested::of(&invoked), None);
    }
}
