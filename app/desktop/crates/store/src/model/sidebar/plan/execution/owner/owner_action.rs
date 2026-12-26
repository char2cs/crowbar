use keymap::Opens;
use serde_json::Value;
use sidebar::{Command, IconTarget, OwnerValues, RowId};

use crate::extensions::ActionOrigin;
use crate::extensions::declaration::views::entry_view::{SPACE_SURFACE, shell_opens};
use crate::extensions::{ActionCall, ActionTarget};
use crate::model::live::State;
use crate::model::live::{Files, PlanError};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::outcome::follow_up::Followed;
use crate::model::sidebar::plan::execution::owner::owner_target::target_of;
use crate::model::sidebar::plan::execution::owner::tracked_action::tracked;
use crate::model::sidebar::plan::icon;
use crate::model::sidebar::reads::{host_of, slot_of};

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
    let followed = Followed::new(extension, Some(space.as_str()));
    if let Some(opens) = opened_instead(state, &host, (extension, action)) {
        return Ok(Plan::of(&host, Vec::new()).then(After::Open { followed, opens }));
    }
    let sent = values_of(files, (action, values.as_ref()))?;
    let call = ActionCall {
        origin: ActionOrigin::User,
        extension: extension.clone(),
        action: action.clone(),
        values: Some(sent).filter(|values| !values.is_null()),
        target: target_on(state, space.as_str(), folder.as_ref())?,
        operation: None,
        consent: None,
        resume_consent: None,
    };
    let plan = Plan::of(&host, vec![call.call()]).then(After::FollowUp(followed));
    if let (OwnerValues::Icon(_), Some(row)) = (values.as_ref(), folder) {
        return Ok(plan.marking(IconTarget::Repo(row.clone())));
    }
    let row = folder.as_ref().map(RowId::as_str);
    Ok(tracked(state, plan, (&call, row)))
}

fn opened_instead(
    state: &State,
    host: &str,
    named: (&str, &str),
) -> Option<Opens> {
    let slot = slot_of(state, host)?;
    shell_opens(&slot.extensions.entries(), named, SPACE_SURFACE)
}

fn target_on(
    state: &State,
    space: &str,
    row: Option<&RowId>,
) -> Result<ActionTarget, PlanError> {
    let Some(row) = row else {
        return Ok(whole(space));
    };
    target_of(state, row).map(|(target, _)| target)
}

fn whole(space: &str) -> ActionTarget {
    ActionTarget {
        space: Some(space.to_owned()),
        ..ActionTarget::default()
    }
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
    use keymap::Opens;
    use serde_json::{Value, json};
    use sidebar::{IconChoice, IconTarget, OwnerValues, ProjectId, SpaceIcon};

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
        let wanted = json!({"id": "git.add-repo", "origin": "user", "spaceId": "p",
            "values": {"path": "/r", "name": ""}});
        assert_eq!(call.body, Some(wanted));
        let after = After::FollowUp(Followed::new("git", Some("p")));
        assert_eq!(plan.after, after);
    }

    #[test]
    fn an_item_without_input_sends_no_values() {
        let plan = run_with("p", &OwnerValues::Given(Value::Null)).unwrap();
        let wanted = json!({"id": "git.add-repo", "origin": "user", "spaceId": "p"});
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

    fn run_on_row(
        row: &str,
        choice: IconChoice,
    ) -> Plan {
        let (state, _) = state();
        let files = FakeFiles::default();
        files.put("/mark.png", b"png");
        let command = Command::OwnerAction {
            space: ProjectId::from("p"),
            folder: Some(RowId::from(row)),
            extension: "git".into(),
            action: "git.change-icon".into(),
            values: Box::new(OwnerValues::Icon(choice)),
        };
        run((&state, &files), &command).unwrap()
    }

    fn set(icon: SpaceIcon) -> IconChoice {
        IconChoice::Set(icon)
    }

    fn icon_choices() -> [(IconChoice, Value); 4] {
        [
            (
                IconChoice::Source("forge".into()),
                json!({"source": "forge"}),
            ),
            (set(SpaceIcon::Default), json!({"icon": ""})),
            (set(SpaceIcon::Emoji("x".into())), json!({"icon": "x"})),
            (
                set(SpaceIcon::Image("/mark.png".into())),
                json!({"image": "cG5n"}),
            ),
        ]
    }

    fn sent_for_bo(values: &Value) -> Value {
        json!({"id": "git.change-icon", "origin": "user", "values": values,
            "spaceId": "p", "folderId": "b", "threadId": "bo"})
    }

    #[test]
    fn an_icon_choice_on_a_row_posts_its_value_to_that_rows_space_folder_and_thread() {
        for (choice, values) in icon_choices() {
            let plan = run_on_row("bo", choice);
            assert_eq!(plan.calls[0].body, Some(sent_for_bo(&values)));
            assert_eq!(plan.marking, Some(IconTarget::Repo(RowId::from("bo"))));
        }
    }

    #[test]
    fn a_row_item_targets_its_row_and_a_space_item_its_space() {
        let plan = run_on_row("rdo", IconChoice::Source("forge".into()));
        let body = plan.calls[0].body.clone().unwrap();
        assert_eq!(
            (&body["spaceId"], &body["folderId"], body.get("threadId")),
            (&json!("p"), &json!("r"), None)
        );
        let space = run_with("p", &OwnerValues::Given(Value::Null)).unwrap();
        let wanted = json!({"id": "git.add-repo", "origin": "user", "spaceId": "p"});
        assert_eq!(space.calls[0].body, Some(wanted));
    }

    fn planned_space_item(
        state: &State,
        action: &str,
    ) -> (usize, After) {
        let command = Command::OwnerAction {
            space: ProjectId::from("p"),
            folder: None,
            extension: "git".into(),
            action: action.into(),
            values: Box::new(OwnerValues::Given(Value::Null)),
        };
        let plan = run((state, &FakeFiles::default()), &command).unwrap();
        (plan.calls.len(), plan.after)
    }

    fn opened_without_a_call(opens: Opens) -> (usize, After) {
        let followed = Followed::new("git", Some("p"));
        (0, After::Open { followed, opens })
    }

    #[tokio::test]
    async fn a_space_item_that_opens_a_tab_or_a_panel_opens_it_and_calls_nothing() {
        let (state, _) = crate::test_support::rigs::modal_rig::rig("enabled:running", None)
            .await
            .unwrap();
        let found = ["git.space-review", "git.space-changes"]
            .map(|action| planned_space_item(&state, action));
        let wanted = [
            Opens::IdeTab("review".into()),
            Opens::Sidebar("changes".into()),
        ]
        .map(opened_without_a_call);
        assert_eq!(found, wanted);
    }

    #[test]
    fn a_failed_action_is_titled_by_its_id() {
        assert_eq!(failure_title("git.add-repo"), "Failed to run git.add-repo");
    }
}
