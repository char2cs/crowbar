use serde_json::Value;
use sidebar::{Command, ModalClose, RowId};
use store::extensions::ModalOpening;

use crate::shell::dialogs::modal::modal_runner::{Closing, FollowUp};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct ModalRun {
    pub(crate) row: RowId,
    pub(crate) host_id: String,
    pub(crate) extension: String,
    pub(crate) on_close: Option<String>,
}

impl ModalRun {
    pub(crate) fn of(
        row: &RowId,
        opening: &ModalOpening,
    ) -> Self {
        Self {
            row: row.clone(),
            host_id: opening.host_id.clone(),
            extension: opening.extension.clone(),
            on_close: opening.on_close.clone(),
        }
    }

    pub(crate) fn closing(
        self,
        result: Option<protocol::ModalResult>,
        operation: String,
    ) -> Closing {
        let (Some(action), Some(result)) = (self.on_close, result) else {
            return Closing::Restore(self.row);
        };
        let then = result.then.as_ref().map(FollowUp::of);
        let command = Command::CloseModal(Box::new(ModalClose {
            row: self.row,
            extension: self.extension,
            action,
            operation,
            values: result.value.filter(|value| !Value::is_null(value)),
            consent: result.consent.map(wire),
            resume_consent: result.resume_consent.map(wire),
        }));
        Closing::Post { command, then }
    }
}

fn wire(consent: protocol::ModalConsent) -> String {
    match consent {
        protocol::ModalConsent::KeepWorkAtRisk => "keep-work-at-risk",
        protocol::ModalConsent::DiscardWorkAtRisk => "discard-work-at-risk",
    }
    .to_owned()
}

#[cfg(test)]
mod tests {
    use protocol::{ModalConsent, ModalResult};
    use serde_json::json;

    use super::*;
    use crate::shell::dialogs::modal::modal_runner::{Refusal, Then};

    fn run(on_close: Option<&str>) -> ModalRun {
        ModalRun {
            row: RowId::from("f"),
            host_id: "local".into(),
            extension: "git".into(),
            on_close: on_close.map(str::to_owned),
        }
    }

    #[test]
    fn a_cancel_or_a_result_without_an_on_close_action_posts_nothing() {
        let result = Some(ModalResult::default());
        let cases = [(run(Some("git.discard-done")), None), (run(None), result)];
        for (run, result) in cases {
            assert_eq!(
                run.closing(result, "op".into()),
                Closing::Restore(RowId::from("f"))
            );
        }
    }

    #[test]
    fn a_result_posts_the_on_close_action_with_its_operation_value_and_consents() {
        let result = ModalResult {
            value: Some(json!({"alsoBranch": true})),
            consent: Some(ModalConsent::DiscardWorkAtRisk),
            resume_consent: Some(ModalConsent::KeepWorkAtRisk),
            ..ModalResult::default()
        };
        let closing = run(Some("git.discard-done")).closing(Some(result), "op-1".into());
        let expected = Command::CloseModal(Box::new(ModalClose {
            row: RowId::from("f"),
            extension: "git".into(),
            action: "git.discard-done".into(),
            operation: "op-1".into(),
            values: Some(json!({"alsoBranch": true})),
            consent: Some("discard-work-at-risk".into()),
            resume_consent: Some("keep-work-at-risk".into()),
        }));
        let post = Closing::Post {
            command: expected,
            then: None,
        };
        assert_eq!(closing, post);
    }

    #[test]
    fn an_absent_consent_stays_absent_so_the_store_keeps_work_at_risk() {
        let closing = run(Some("a")).closing(Some(ModalResult::default()), "op".into());
        let Closing::Post {
            command: Command::CloseModal(close),
            ..
        } = closing
        else {
            panic!("posted");
        };
        let ModalClose {
            consent,
            resume_consent,
            values,
            ..
        } = *close;
        assert_eq!((consent, resume_consent, values), (None, None, None));
    }

    fn following(then: Value) -> ModalResult {
        ModalResult {
            then: Some(then),
            ..ModalResult::default()
        }
    }

    fn then_of(closing: Closing) -> Option<Then> {
        match closing {
            Closing::Post { then, .. } => then,
            Closing::Restore(_) => None,
        }
    }

    #[test]
    fn a_result_carries_its_follow_up_parsed_or_refused_beside_the_post() {
        let cases = [
            (
                json!({"kind": "open-ide-tab", "tab": "review"}),
                Ok(FollowUp::IdeTab {
                    tab: "review".into(),
                    params: Vec::new(),
                }),
            ),
            (
                json!({"kind": "open-thread", "thread": "t"}),
                Err(Refusal::Unfollowable("open-thread".to_owned())),
            ),
        ];
        for (then, wanted) in cases {
            let closing = run(Some("a")).closing(Some(following(then)), "op".into());
            assert_eq!(then_of(closing), Some(wanted));
        }
    }
}
