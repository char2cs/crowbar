use std::collections::BTreeMap;
use std::sync::Arc;

use serde_json::json;

use crate::extensions::invocation::actions::action_call::ActionCall;
use crate::extensions::invocation::actions::request::action_origin::ActionOrigin;
use crate::extensions::invocation::actions::request::action_target::ActionTarget;
use crate::model::live::State;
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
        (pane, thread): (&str, &str),
        action: &SlotAction,
    ) -> bool {
        let Some(plan) = self
            .hub
            .read(|state| plan_of(state, (pane, thread), action))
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
    (pane, thread): (&str, &str),
    action: &SlotAction,
) -> Option<Plan> {
    let space = crate::model::live::chat_project::of(state, thread)?;
    let slot = host_of(state, &space)?;
    let followed = Followed::new(&action.extension, Some(&space)).started_by(pane);
    let failure = format!("Failed to run {}", action.action);
    let values = (!action.params.is_empty()).then(|| json!(action.params));
    let call = ActionCall {
        extension: action.extension.clone(),
        action: action.action.clone(),
        values,
        origin: ActionOrigin::Page,
        target: ActionTarget {
            space: Some(space),
            folder: None,
            thread: Some(thread.to_owned()),
        },
        operation: None,
        consent: None,
        resume_consent: None,
    };
    let plan = Plan::of(&slot.spec.id, vec![call.call()]).then(After::FollowUp(followed));
    Some(plan.failing_as(Some(failure)))
}

#[cfg(test)]
mod tests {
    use super::*;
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

    #[test]
    fn a_slot_action_posts_as_the_page_for_the_thread_in_its_space() {
        let (state, _) = state();
        let base = json!({
            "id": "git.branch-out-retry", "origin": "page", "spaceId": "p", "threadId": "hc"
        });
        let with_values = json!({
            "id": "git.branch-out-retry", "origin": "page", "spaceId": "p", "threadId": "hc",
            "values": {"branch": "feat/x"}
        });
        let cases = [
            (action(&[]), base),
            (action(&[("branch", "feat/x")]), with_values),
        ];
        for (asked, body) in cases {
            let plan =
                plan_of(&state, ("pane-1", "hc"), &asked).expect("a thread of a known space");
            assert_eq!(plan.host, "local");
            assert_eq!(plan.calls[0].path, "/v1/ext/git/action");
            assert_eq!(plan.calls[0].body, Some(body));
            let followed = Followed::new("git", Some("p")).started_by("pane-1");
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
        assert!(plan_of(&state, ("pane-1", "gone"), &action(&[])).is_none());
    }
}
