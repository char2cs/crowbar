use sidebar::Command;

use crate::extensions::{ActionCall, ActionOrigin, ActionTarget};
use crate::live::PlanError;
use crate::live::State;
use crate::plan::Plan;
use crate::reads::host_of;

pub(crate) fn run(
    state: &State,
    command: &Command,
) -> Result<Plan, PlanError> {
    let Command::OwnerAction {
        space,
        extension,
        action,
        values,
        ..
    } = command
    else {
        return Err(PlanError::NotADataCommand(format!("{command:?}")));
    };
    let host = host_of(state, space.as_str())
        .map(|slot| slot.spec.id.clone())
        .ok_or(PlanError::SpaceNotLoaded)?;
    let values = values
        .given()
        .ok_or_else(|| PlanError::NotADataCommand(format!("{action} still asks for input")))?;
    let call = ActionCall {
        extension: extension.clone(),
        action: action.clone(),
        values: Some(values.clone()).filter(|values| !values.is_null()),
        origin: ActionOrigin::User,
        target: ActionTarget::default(),
    };
    Ok(Plan::of(&host, vec![call.call()]))
}

pub(crate) fn failure_title(action: &str) -> String {
    format!("Failed to run {action}")
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};
    use sidebar::{OwnerValues, ProjectId};

    use super::*;
    use crate::test_support::state;

    fn run_with(
        space: &str,
        values: &OwnerValues,
    ) -> Result<Plan, PlanError> {
        let (state, _) = state();
        let command = Command::OwnerAction {
            space: ProjectId::from(space),
            folder: None,
            extension: "git".into(),
            action: "git.add-repo".into(),
            values: Box::new(values.clone()),
        };
        run(&state, &command)
    }

    #[test]
    fn collected_values_go_to_the_owners_action_on_the_spaces_host() {
        let values = OwnerValues::Given(json!({"path": "/r", "name": ""}));
        let plan = run_with("p", &values).unwrap();
        let call = &plan.calls[0];
        assert_eq!(
            (plan.host.as_str(), call.method, call.path.as_str()),
            ("local", "POST", "/v1/ext/git/action")
        );
        let wanted =
            json!({"id": "git.add-repo", "origin": "user", "values": {"path": "/r", "name": ""}});
        assert_eq!(call.body, Some(wanted));
    }

    #[test]
    fn an_item_without_input_sends_no_values() {
        let plan = run_with("p", &OwnerValues::Given(Value::Null)).unwrap();
        let wanted = json!({"id": "git.add-repo", "origin": "user"});
        assert_eq!(plan.calls[0].body, Some(wanted));
    }

    #[test]
    fn a_pending_prompt_or_an_unknown_space_plans_nothing() {
        let asking = OwnerValues::Directory {
            title: "T".into(),
            submit: "S".into(),
        };
        let cases = [
            ("p", asking, "NotADataCommand"),
            ("ghost", OwnerValues::Given(Value::Null), "SpaceNotLoaded"),
        ];
        for (space, values, error) in cases {
            let refused = run_with(space, &values).unwrap_err();
            assert!(format!("{refused:?}").starts_with(error), "{refused:?}");
        }
    }

    #[test]
    fn a_failed_action_is_titled_by_its_id() {
        assert_eq!(failure_title("git.add-repo"), "Failed to run git.add-repo");
    }
}
