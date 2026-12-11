use std::collections::BTreeMap;

use daemonapi::{Client, Frame};

use crate::error::Result;
use crate::footer::answer_view::AnswerView;
use crate::footer::contributor::Contributor;
use crate::footer::contributor_state::ContributorState;
use crate::footer::deadline::Deadline;
use crate::footer::question::Question;
use crate::footer::submission::Submission;
use crate::space_scope::scope_of;

const SLOT_CHANGED: &str = "slot.changed";

#[derive(Debug)]
pub struct Contributors {
    question: Question,
    list: Vec<Contributor>,
    deadline: Deadline,
    chosen: BTreeMap<(String, String), String>,
}

fn contributor_of(
    answer: AnswerView,
    deadline: Deadline,
) -> Option<Contributor> {
    let extension = answer.extension.clone();
    ContributorState::of(answer, deadline).map(|state| Contributor { extension, state })
}

impl Contributors {
    pub async fn pull(
        client: &Client,
        question: Question,
    ) -> Result<Self> {
        let mut contributors = Self {
            question,
            list: Vec::new(),
            deadline: Deadline::Open,
            chosen: BTreeMap::new(),
        };
        contributors.refresh(client).await?;
        Ok(contributors)
    }

    pub async fn refresh(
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

    pub async fn retry(
        &mut self,
        client: &Client,
    ) -> Result<()> {
        self.deadline = Deadline::Open;
        self.refresh(client).await
    }

    pub fn expire(&mut self) {
        self.deadline = Deadline::Passed;
        self.list
            .iter_mut()
            .filter(|contributor| contributor.state == ContributorState::Waiting)
            .for_each(|contributor| contributor.state = ContributorState::DidNotAnswer);
    }

    pub fn hears(
        &self,
        frame: &Frame,
    ) -> bool {
        matches!(
            frame,
            Frame::Signal { scope, kind, .. }
                if *scope == scope_of(self.question.space()) && kind == SLOT_CHANGED
        )
    }

    pub fn question(&self) -> &Question {
        &self.question
    }

    pub fn list(&self) -> &[Contributor] {
        &self.list
    }

    pub fn choose(
        &mut self,
        (extension, field): (&str, &str),
        value: &str,
    ) {
        self.chosen
            .insert((extension.to_owned(), field.to_owned()), value.to_owned());
    }

    pub fn submissions(&self) -> Vec<Submission> {
        self.list
            .iter()
            .filter_map(|contributor| self.submission_of(contributor))
            .collect()
    }

    fn submission_of(
        &self,
        contributor: &Contributor,
    ) -> Option<Submission> {
        let ContributorState::Ready(footer) = &contributor.state else {
            return None;
        };
        let values = footer
            .fields
            .iter()
            .filter_map(|field| {
                let key = (contributor.extension.clone(), field.id.clone());
                let value = self.chosen.get(&key).or(field.default.as_ref())?;
                Some((field.id.clone(), value.clone()))
            })
            .collect();
        Some(Submission {
            extension: contributor.extension.clone(),
            submit: footer.submit.clone(),
            values,
        })
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::HostId;

    use super::*;
    use crate::footer::mode::Mode;
    use crate::test_support::FakeDaemon;

    const PATH: &str = "/v1/slots/new-thread.footer?space=s1&folder=f1&mode=new";
    const OTHER_PATH: &str = "/v1/slots/new-thread.footer?space=s1&folder=f2&mode=new";
    const SLOW: &str = r#"[{"extension":"git","status":"pending"},{"extension":"wf","status":"ready","footer":{"fields":[{"id":"plan","label":"Plan","kind":"text","required":false,"default":"fast"}],"submit":"wf.go"}}]"#;
    const SETTLED: &str = r#"[{"extension":"git","status":"ready","footer":{"fields":[{"id":"where","label":"Where","kind":"select","required":true,"default":"worktree"},{"id":"name","label":"Name","kind":"text","required":false}],"submit":"git.new-thread"}},{"extension":"wf","status":"ready","footer":{"fields":[{"id":"plan","label":"Plan","kind":"text","required":false,"default":"fast"}],"submit":"wf.go"}}]"#;

    const CASES: &[(&str, bool)] = &[
        (
            r#"{"t":"signal","scope":"space:s1","kind":"slot.changed"}"#,
            true,
        ),
        (
            r#"{"t":"signal","scope":"space:s2","kind":"slot.changed"}"#,
            false,
        ),
        (
            r#"{"t":"signal","scope":"space:s1","kind":"decorations.changed"}"#,
            false,
        ),
        (r#"{"t":"synced","scope":"space:s1"}"#, false),
    ];

    fn assert_hearing(contributors: &Contributors) {
        for (text, expected) in CASES {
            let frame = Frame::decode(text).unwrap();
            assert_eq!(contributors.hears(&frame), *expected, "{text}");
        }
    }

    type Flat = (String, String, Vec<(String, String)>);

    fn flattened(sent: Submission) -> Flat {
        (
            sent.extension,
            sent.submit,
            sent.values.into_iter().collect(),
        )
    }

    fn rig() -> (Arc<FakeDaemon>, Client) {
        let daemon = FakeDaemon::shared();
        let client = Client::new(Arc::clone(&daemon) as _, HostId::new("local").unwrap());
        (daemon, client)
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
        let mut contributors = Contributors::pull(&client, question()).await.unwrap();
        assert_eq!(states(&contributors), [("git", "waiting"), ("wf", "ready")]);
        assert_hearing(&contributors);
        daemon.ok("GET", PATH, SETTLED);
        contributors.refresh(&client).await.unwrap();
        assert_eq!(states(&contributors), [("git", "ready"), ("wf", "ready")]);
    }

    #[tokio::test]
    async fn at_the_hard_stop_a_silent_contributor_did_not_answer_until_retry_asks_again() {
        let (daemon, client) = rig();
        daemon.ok("GET", PATH, SLOW);
        let mut contributors = Contributors::pull(&client, question()).await.unwrap();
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
        let first = Contributors::pull(&client, question()).await.unwrap();
        let second = Contributors::pull(&client, Question::new("s1", "f2", Mode::New))
            .await
            .unwrap();
        assert_eq!((first.list().len(), second.list().len()), (2, 0));
        let asked: Vec<String> = daemon.seen().into_iter().map(|seen| seen.path).collect();
        assert_eq!(asked, [PATH, OTHER_PATH]);
    }

    #[tokio::test]
    async fn a_refused_pull_is_an_error_and_keeps_the_last_list() {
        let (daemon, client) = rig();
        daemon.ok("GET", PATH, SETTLED);
        let mut contributors = Contributors::pull(&client, question()).await.unwrap();
        daemon.answer(("GET", PATH), 500, r#"{"success":false,"error":"boom"}"#);
        assert!(contributors.refresh(&client).await.is_err());
        assert_eq!(contributors.list().len(), 2);
    }

    #[tokio::test]
    async fn values_not_chosen_are_each_contributors_defaults_and_travel_with_its_submit() {
        let (daemon, client) = rig();
        daemon.ok("GET", PATH, SETTLED);
        let mut contributors = Contributors::pull(&client, question()).await.unwrap();
        contributors.choose(("git", "name"), "feat/x");
        let submissions = contributors.submissions();
        let flat: Vec<Flat> = submissions.into_iter().map(flattened).collect();
        let pair = |key: &str, value: &str| (key.to_owned(), value.to_owned());
        assert_eq!(
            flat,
            [
                (
                    "git".to_owned(),
                    "git.new-thread".to_owned(),
                    vec![pair("name", "feat/x"), pair("where", "worktree")]
                ),
                (
                    "wf".to_owned(),
                    "wf.go".to_owned(),
                    vec![pair("plan", "fast")]
                ),
            ]
        );
    }

    #[tokio::test]
    async fn a_contributor_that_has_not_answered_sends_no_submission() {
        let (daemon, client) = rig();
        daemon.ok("GET", PATH, SLOW);
        let contributors = Contributors::pull(&client, question()).await.unwrap();
        let sent: Vec<String> = contributors
            .submissions()
            .into_iter()
            .map(|sent| sent.extension)
            .collect();
        assert_eq!(sent, ["wf"]);
    }
}
