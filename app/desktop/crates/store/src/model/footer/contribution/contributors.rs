use daemonapi::Client;

use crate::error::Result;
use crate::footer::asking::question::Question;
use crate::footer::contribution::contributor::Contributor;
use crate::footer::contribution::contributor_state::ContributorState;
use crate::footer::running::deadline::Deadline;
use crate::footer::views::answer_view::AnswerView;

#[derive(Debug)]
pub(crate) struct Contributors {
    question: Question,
    list: Vec<Contributor>,
    deadline: Deadline,
}

fn contributor_of(
    answer: AnswerView,
    deadline: Deadline,
) -> Option<Contributor> {
    let extension = answer.extension.clone();
    ContributorState::of(answer, deadline).map(|state| Contributor { extension, state })
}

impl Contributors {
    pub(crate) fn new(question: Question) -> Self {
        Self {
            question,
            list: Vec::new(),
            deadline: Deadline::Open,
        }
    }

    pub(crate) async fn refresh(
        &mut self,
        client: &Client,
    ) -> Result<()> {
        let answers: Vec<AnswerView> = client.read(self.question.path()).await?;
        let deadline = self.deadline;
        self.list = answers
            .into_iter()
            .filter_map(|answer| contributor_of(answer, deadline))
            .collect();
        Ok(())
    }

    pub(crate) async fn retry(
        &mut self,
        client: &Client,
    ) -> Result<()> {
        self.deadline = Deadline::Open;
        self.refresh(client).await
    }

    pub(crate) fn expire(&mut self) {
        self.deadline = Deadline::Passed;
        self.list
            .iter_mut()
            .filter(|contributor| contributor.state == ContributorState::Waiting)
            .for_each(|contributor| contributor.state = ContributorState::DidNotAnswer);
    }

    pub(crate) fn question(&self) -> &Question {
        &self.question
    }

    pub(crate) fn list(&self) -> &[Contributor] {
        &self.list
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::HostId;

    use super::*;
    use crate::footer::asking::mode::Mode;
    use crate::footer::views::footer_view::FooterView;
    use crate::test_support::FakeDaemon;

    const PATH: &str = "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new";
    const OTHER_PATH: &str = "/v1/slots/new-thread.footer?space=s1&folder=f2&mode=new";
    const SLOW: &str = r#"[{"extension":"git","status":"pending"},{"extension":"wf","status":"ready","footer":{"fields":[{"id":"plan","label":"Plan","kind":"text","required":false,"default":"fast"}],"submit":"wf.go"}}]"#;
    const SETTLED: &str = r#"[{"extension":"git","status":"ready","footer":{"fields":[{"id":"where","label":"Where","kind":"select","required":true,"default":"worktree"},{"id":"name","label":"Name","kind":"text","required":false}],"submit":"git.new-thread"}},{"extension":"wf","status":"ready","footer":{"fields":[{"id":"plan","label":"Plan","kind":"text","required":false,"default":"fast"}],"submit":"wf.go"}}]"#;

    fn rig() -> (Arc<FakeDaemon>, Client) {
        let daemon = FakeDaemon::shared();
        let client = Client::new(Arc::clone(&daemon) as _, HostId::new("local").unwrap());
        (daemon, client)
    }

    async fn pulled(
        client: &Client,
        question: Question,
    ) -> Contributors {
        let mut contributors = Contributors::new(question);
        contributors.refresh(client).await.unwrap();
        contributors
    }

    fn question() -> Question {
        Question::new("s1", "f1", Mode::New)
    }

    fn states(contributors: &Contributors) -> Vec<(&str, &'static str)> {
        contributors
            .list()
            .iter()
            .map(|contributor| {
                let state = match contributor.state {
                    ContributorState::Waiting => "waiting",
                    ContributorState::Ready(_) => "ready",
                    ContributorState::DidNotAnswer => "did not answer",
                };
                (contributor.extension.as_str(), state)
            })
            .collect()
    }

    #[tokio::test]
    async fn the_pull_returns_the_merged_list_and_a_late_answer_fills_in_on_slot_changed() {
        let (daemon, client) = rig();
        daemon.ok("GET", PATH, SLOW);
        let mut contributors = pulled(&client, question()).await;
        assert_eq!(states(&contributors), [("git", "waiting"), ("wf", "ready")]);
        daemon.ok("GET", PATH, SETTLED);
        contributors.refresh(&client).await.unwrap();
        assert_eq!(states(&contributors), [("git", "ready"), ("wf", "ready")]);
    }

    #[tokio::test]
    async fn at_the_hard_stop_a_silent_contributor_did_not_answer_until_retry_asks_again() {
        let (daemon, client) = rig();
        daemon.ok("GET", PATH, SLOW);
        let mut contributors = pulled(&client, question()).await;
        contributors.expire();
        assert_eq!(
            states(&contributors),
            [("git", "did not answer"), ("wf", "ready")]
        );
        contributors.refresh(&client).await.unwrap();
        assert_eq!(
            states(&contributors),
            [("git", "did not answer"), ("wf", "ready")]
        );
        contributors.retry(&client).await.unwrap();
        assert_eq!(states(&contributors), [("git", "waiting"), ("wf", "ready")]);
    }

    #[tokio::test]
    async fn a_new_parent_asks_again_with_nothing_kept() {
        let (daemon, client) = rig();
        daemon.ok("GET", PATH, SETTLED);
        daemon.ok("GET", OTHER_PATH, "[]");
        let first = pulled(&client, question()).await;
        let second = pulled(&client, Question::new("s1", "f2", Mode::New)).await;
        assert_eq!((first.list().len(), second.list().len()), (2, 0));
        let asked: Vec<String> = daemon.seen().into_iter().map(|seen| seen.path).collect();
        assert_eq!(asked, [PATH, OTHER_PATH]);
    }

    fn holding(state: ContributorState) -> Contributors {
        let mut contributors = Contributors::new(question());
        contributors.list = vec![Contributor {
            extension: "git".into(),
            state,
        }];
        contributors
    }

    #[test]
    fn expiring_turns_only_the_waiting_into_did_not_answer() {
        let footer: FooterView = serde_json::from_str(r#"{"fields":[],"submit":"x.go"}"#).unwrap();
        let cases = [
            (ContributorState::Waiting, ContributorState::DidNotAnswer),
            (
                ContributorState::DidNotAnswer,
                ContributorState::DidNotAnswer,
            ),
            (
                ContributorState::Ready(footer.clone()),
                ContributorState::Ready(footer),
            ),
        ];
        for (before, after) in cases {
            let mut contributors = holding(before);
            contributors.expire();
            assert_eq!(contributors.list()[0].state, after);
        }
    }

    #[tokio::test]
    async fn a_refused_pull_is_an_error_and_keeps_the_last_list() {
        let (daemon, client) = rig();
        daemon.ok("GET", PATH, SETTLED);
        let mut contributors = pulled(&client, question()).await;
        daemon.answer(("GET", PATH), 500, r#"{"success":false,"error":"boom"}"#);
        assert!(contributors.refresh(&client).await.is_err());
        assert_eq!(contributors.list().len(), 2);
    }
}
