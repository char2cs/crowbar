use crate::footer::running::deadline::Deadline;
use crate::footer::views::answer_view::AnswerView;
use crate::footer::views::footer_view::FooterView;

const READY: &str = "ready";
const PENDING: &str = "pending";
const TIMED_OUT: &str = "timed-out";
const FAILED: &str = "failed";

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ContributorState {
    Waiting,
    Ready(FooterView),
    DidNotAnswer,
}

impl ContributorState {
    pub(crate) fn of(
        answer: AnswerView,
        deadline: Deadline,
    ) -> Option<Self> {
        match (answer.status.as_str(), answer.footer) {
            (READY, Some(footer)) => Some(Self::Ready(footer)),
            (PENDING, _) if deadline == Deadline::Passed => Some(Self::DidNotAnswer),
            (PENDING, _) => Some(Self::Waiting),
            (TIMED_OUT | FAILED, _) => Some(Self::DidNotAnswer),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn answer(
        status: &str,
        footer: Option<&str>,
    ) -> AnswerView {
        let footer = footer.map(|submit| {
            serde_json::from_str(&format!(r#"{{"fields":[],"submit":"{submit}"}}"#)).unwrap()
        });
        AnswerView {
            extension: "git".into(),
            status: status.into(),
            footer,
        }
    }

    #[test]
    fn a_status_becomes_a_state_and_an_unknown_or_empty_answer_is_skipped() {
        let ready = ContributorState::of(answer("ready", Some("go")), Deadline::Open);
        assert!(matches!(ready, Some(ContributorState::Ready(footer)) if footer.submit == "go"));
        let cases = [
            (
                answer("pending", None),
                Deadline::Open,
                Some(ContributorState::Waiting),
            ),
            (
                answer("pending", None),
                Deadline::Passed,
                Some(ContributorState::DidNotAnswer),
            ),
            (
                answer("timed-out", None),
                Deadline::Open,
                Some(ContributorState::DidNotAnswer),
            ),
            (
                answer("failed", None),
                Deadline::Open,
                Some(ContributorState::DidNotAnswer),
            ),
            (answer("ready", None), Deadline::Open, None),
            (answer("sparkling", None), Deadline::Open, None),
        ];
        for (answer, past, expected) in cases {
            let status = answer.status.clone();
            assert_eq!(
                ContributorState::of(answer, past),
                expected,
                "{status} {past:?}"
            );
        }
    }
}
