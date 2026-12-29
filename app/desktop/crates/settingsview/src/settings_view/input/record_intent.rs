use settings::{Effect, RecordCommand};

use crate::interaction::Intent;
use crate::settings_view::SettingsView;

impl SettingsView {
    pub(super) fn record_confirm(intent: &Intent) -> Option<settings::Confirm> {
        let Intent::RunRecord { action, .. } = intent else {
            return None;
        };
        action.confirmation().cloned()
    }

    pub(super) fn record_effect(intent: Intent) -> Option<Effect> {
        let (source, record, command) = match intent {
            Intent::Flag {
                source,
                record,
                flag,
                on,
            } => (source, record, RecordCommand::SetFlag { flag, on }),
            Intent::Reorder { source, record, to } => (source, record, RecordCommand::Move { to }),
            Intent::RunRecord {
                source,
                record,
                action,
            } => (
                source,
                record,
                RecordCommand::Run {
                    action: action.id().to_owned(),
                },
            ),
            Intent::Retry(source) => (source, String::new(), RecordCommand::Refresh),
            _ => return None,
        };
        Some(Effect::Record {
            source,
            record,
            command,
        })
    }
}

#[cfg(test)]
mod tests {
    use settings::{Confirm, RecordAction};

    use super::*;

    fn run(action: RecordAction) -> Intent {
        Intent::RunRecord {
            source: "agents".to_owned(),
            record: "mine".to_owned(),
            action,
        }
    }

    #[test]
    fn a_record_intent_becomes_its_command_with_the_question_it_asks_first() {
        let question = Confirm::new("Remove Mine?", "It goes.", "Remove");
        let remove = run(RecordAction::text("remove", "Remove").confirm(question.clone()));
        assert_eq!(SettingsView::record_confirm(&remove), Some(question));
        let command = RecordCommand::Run {
            action: "remove".to_owned(),
        };
        let wanted = Effect::Record {
            source: "agents".to_owned(),
            record: "mine".to_owned(),
            command,
        };
        assert_eq!(SettingsView::record_effect(remove), Some(wanted));
        assert_eq!(SettingsView::record_effect(Intent::Land), None);
    }
}
