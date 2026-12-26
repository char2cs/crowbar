use std::collections::BTreeMap;
use std::sync::Arc;

use serde_json::json;

use crate::extensions::ActionOrigin;
use crate::extensions::declaration::views::entry_view::shell_opens;
use crate::extensions::invocation::actions::action_call::ActionCall;
use crate::extensions::invocation::actions::request::action_target::ActionTarget;
use crate::extensions::invocation::commands::composer_actions::SURFACE;
use crate::model::live::{Follower, Origin, State};
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::outcome::follow_up::Followed;
use crate::model::sidebar::plan::{Plan, execution::runner};
use crate::model::sidebar::reads::host_of;
use crate::store::Store;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SlotAction {
    pub extension: String,
    pub action: String,
    pub params: BTreeMap<String, String>,
}

impl Store {
    pub fn run_slot_action(
        &self,
        asked: (&str, &str, Follower),
        action: &SlotAction,
    ) -> bool {
        let (pane, thread, window) = asked;
        let origin = Origin {
            window,
            thread: Some(thread.to_owned()),
        };
        let Some(plan) = self
            .hub
            .read(|state| plan_of(state, (pane, origin), action))
        else {
            return false;
        };
        let (hub, outcome) = (Arc::clone(&self.hub), Arc::clone(&self.commands.outcome));
        self.commands
            .handle
            .spawn(async move { runner::run(&hub, plan, &outcome).await });
        true
    }
}

fn plan_of(
    state: &State,
    (pane, origin): (&str, Origin),
    action: &SlotAction,
) -> Option<Plan> {
    let thread = origin.thread.clone()?;
    let thread = thread.as_str();
    let space = crate::model::live::chat_project::of(state, thread)?;
    let slot = host_of(state, &space)?;
    let followed = Followed::new(&action.extension, Some(&space)).started_by(pane);
    let named = (action.extension.as_str(), action.action.as_str());
    if let Some(opens) = shell_opens(&slot.extensions.entries(), named, SURFACE) {
        let plan = Plan::of(&slot.spec.id, Vec::new()).then(After::Open { followed, opens });
        return Some(plan.asked_from(origin));
    }
    let failure = format!("Failed to run {}", action.action);
    let values = (!action.params.is_empty()).then(|| json!(action.params));
    let call = ActionCall {
        origin: ActionOrigin::User,
        extension: action.extension.clone(),
        action: action.action.clone(),
        values,
        target: ActionTarget {
            space: Some(space),
            folder: None,
            thread: Some(thread.to_owned()),
        },
        operation: None,
        consent: None,
        resume_consent: None,
    };
    let plan = Plan::of(&slot.spec.id, vec![call.call()])
        .then(After::FollowUp(followed))
        .asked_from(origin);
    Some(plan.failing_as(Some(failure)))
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;

    use super::*;
    use crate::model::live::{Hub, Outcome, OutcomeSink};
    use crate::test_support::state;

    fn action(params: &[(&str, &str)]) -> SlotAction {
        SlotAction {
            extension: "git".into(),
            action: "git.branch-out-retry".into(),
            params: params
                .iter()
                .map(|(key, value)| ((*key).to_owned(), (*value).to_owned()))
                .collect(),
        }
    }

    fn asked_by(thread: &str) -> Origin {
        Origin {
            window: Follower::MAIN,
            thread: Some(thread.into()),
        }
    }

    #[test]
    fn a_slot_action_posts_as_the_users_click_for_the_thread_in_its_space() {
        let (state, _) = state();
        let base = json!({
            "id": "git.branch-out-retry", "origin": "user", "spaceId": "p", "threadId": "hc"
        });
        let with_values = json!({
            "id": "git.branch-out-retry", "origin": "user", "spaceId": "p", "threadId": "hc",
            "values": {"branch": "feat/x"}
        });
        let cases = [
            (action(&[]), base),
            (action(&[("branch", "feat/x")]), with_values),
        ];
        for (asked, body) in cases {
            let plan = plan_of(&state, ("pane-1", asked_by("hc")), &asked)
                .expect("a thread of a known space");
            assert_eq!(plan.host, "local");
            assert_eq!(plan.calls[0].path, "/v1/ext/git/action");
            assert_eq!(plan.calls[0].body, Some(body));
            let followed = Followed::new("git", Some("p"))
                .started_by("pane-1")
                .asked_from(asked_by("hc"));
            assert_eq!(plan.after, After::FollowUp(followed));
            assert_eq!(
                plan.failure.as_deref(),
                Some("Failed to run git.branch-out-retry")
            );
        }
    }

    #[test]
    fn a_thread_that_is_not_loaded_plans_nothing() {
        let (state, _) = state();
        assert!(plan_of(&state, ("pane-1", asked_by("gone")), &action(&[])).is_none());
    }

    async fn sent_and_heard(action: &str) -> (usize, Vec<Outcome>) {
        let (state, daemon) = crate::test_support::rigs::modal_rig::rig("enabled:running", None)
            .await
            .unwrap();
        let asked = SlotAction {
            extension: "git".into(),
            action: action.into(),
            params: BTreeMap::new(),
        };
        let plan = plan_of(&state, ("pane-1", asked_by("hc")), &asked).expect("a known thread");
        let heard = Arc::new(Mutex::new(Vec::new()));
        let keep = Arc::clone(&heard);
        let sink: OutcomeSink = Arc::new(move |outcome| keep.lock().unwrap().push(outcome));
        let before = daemon.seen().len();
        runner::run(&Hub::new(state, Arc::new(|| {})), plan, &sink).await;
        let outcomes = heard.lock().unwrap().clone();
        (daemon.seen().len() - before, outcomes)
    }

    #[tokio::test]
    async fn a_composer_item_that_opens_a_tab_or_a_panel_opens_it_and_calls_nothing() {
        let tab = Outcome::OpenIdeTab {
            extension: "git".into(),
            tab: "review".into(),
            params: Vec::new(),
        };
        let panel = Outcome::ShowPanel(sidebar::ExtensionPanel::new("git", "changes"));
        let heard = [
            sent_and_heard("git.compose-review").await,
            sent_and_heard("git.compose-changes").await,
        ];
        let addressed = |then| Outcome::AskedFrom {
            origin: asked_by("hc"),
            then: Box::new(then),
        };
        assert_eq!(
            heard,
            [(0, vec![addressed(tab)]), (0, vec![addressed(panel)])]
        );
    }
}
