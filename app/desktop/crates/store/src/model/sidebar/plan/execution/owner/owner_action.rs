use serde_json::Value;
use sidebar::{Command, IconTarget, OwnerValues};

use crate::extensions::{ActionCall, ActionOrigin, ActionTarget};
use crate::model::live::State;
use crate::model::live::{Files, PlanError};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::outcome::follow_up::Followed;
use crate::model::sidebar::plan::icon;
use crate::model::sidebar::reads::host_of;

pub(crate) fn run(
    (state, files): (&State, &dyn Files),
    command: &Command,
) -> Result<Plan, PlanError> {
    let Command::OwnerAction {
        space,
        folder,
        extension,
        action,
        values,
    } = command
    else {
        return Err(PlanError::NotADataCommand(format!("{command:?}")));
    };
    let host = host_of(state, space.as_str())
        .map(|slot| slot.spec.id.clone())
        .ok_or(PlanError::SpaceNotLoaded)?;
    let sent = values_of(files, (action, values.as_ref()))?;
    let call = ActionCall {
        extension: extension.clone(),
        action: action.clone(),
        values: Some(sent).filter(|values| !values.is_null()),
        origin: ActionOrigin::User,
        target: ActionTarget::default(),
        operation: None,
        consent: None,
        resume_consent: None,
    };
    let followed = Followed::new(extension, Some(space.as_str()));
    let plan = Plan::of(&host, vec![call.call()]).then(After::FollowUp(followed));
    let marking = match (values.as_ref(), folder) {
        (OwnerValues::Icon(_), Some(row)) => Some(IconTarget::Repo(row.clone())),
        _ => None,
    };
    Ok(match marking {
        Some(target) => plan.marking(target),
        None => plan,
    })
}

fn values_of(
    files: &dyn Files,
    (action, values): (&str, &OwnerValues),
) -> Result<Value, PlanError> {
    match values {
        OwnerValues::Given(given) => Ok(given.clone()),
        OwnerValues::Icon(choice) => icon::values(files, choice),
        OwnerValues::Directory { .. } => Err(PlanError::NotADataCommand(format!(
            "{action} still asks for input"
        ))),
    }
}

pub(crate) fn failure_title(action: &str) -> String {
    format!("Failed to run {action}")
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};
    use sidebar::{IconChoice, IconTarget, OwnerValues, ProjectId, RowId};

    use super::*;
    use crate::test_support::{FakeFiles, state};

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
        run((&state, &FakeFiles::default()), &command)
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
        let after = After::FollowUp(Followed::new("git", Some("p")));
        assert_eq!(plan.after, after);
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
    fn an_icon_choice_posts_its_value_to_the_icon_action_and_marks_the_folder_busy() {
        let (state, _) = state();
        let command = Command::OwnerAction {
            space: ProjectId::from("p"),
            folder: Some(RowId::from("rdo")),
            extension: "git".into(),
            action: "git.change-icon".into(),
            values: Box::new(OwnerValues::Icon(IconChoice::Source("forge".into()))),
        };
        let plan = run((&state, &FakeFiles::default()), &command).unwrap();
        let wanted =
            json!({"id": "git.change-icon", "origin": "user", "values": {"source": "forge"}});
        assert_eq!(plan.calls[0].body, Some(wanted));
        assert_eq!(plan.marking, Some(IconTarget::Repo(RowId::from("rdo"))));
    }

    #[test]
    fn a_failed_action_is_titled_by_its_id() {
        assert_eq!(failure_title("git.add-repo"), "Failed to run git.add-repo");
    }
}
