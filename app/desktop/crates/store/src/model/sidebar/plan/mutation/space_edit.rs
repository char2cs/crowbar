use daemonapi::Call;
use serde_json::json;
use sidebar::ProjectId;

use crate::model::live::Intent;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::reads::host_of;

pub(crate) fn rename_project(
    state: &State,
    (project, name): (&ProjectId, &str),
) -> Result<Plan, PlanError> {
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let call = Call::patch(daemonapi::Route::space(project.as_str())).json(json!({"name": name}));
    let intent = Intent::SpaceNamed {
        space: project.as_str().to_owned(),
        name: name.to_owned(),
    };
    Ok(Plan::of(&slot.spec.id, vec![call]).intending(intent))
}

pub(crate) fn theme_project(
    state: &State,
    (project, theme): (&ProjectId, &str),
) -> Result<Plan, PlanError> {
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let call = Call::patch(daemonapi::Route::space(project.as_str())).json(json!({"theme": theme}));
    let intent = Intent::SpaceThemed {
        space: project.as_str().to_owned(),
        theme: theme.to_owned(),
    };
    Ok(Plan::of(&slot.spec.id, vec![call]).intending(intent))
}

pub(crate) fn remove_project(
    state: &State,
    project: &ProjectId,
) -> Result<Plan, PlanError> {
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let call = Call::delete(daemonapi::Route::space(project.as_str()))
        .idempotent(&daemonapi::Uuid::random().to_string());
    Ok(Plan::of(&slot.spec.id, vec![call]))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    fn sent(plan: &Plan) -> (&str, &str) {
        (plan.calls[0].method, plan.calls[0].path.as_str())
    }

    #[test]
    fn a_space_is_renamed_themed_and_deleted_under_its_own_route() {
        let (state, _) = state();
        let project = ProjectId::from("p");
        let renamed = rename_project(&state, (&project, "Web")).unwrap();
        assert_eq!(sent(&renamed), ("PATCH", "/v1/spaces/p"));
        let themed = theme_project(&state, (&project, "{}")).unwrap();
        assert_eq!(sent(&themed), ("PATCH", "/v1/spaces/p"));
        assert_eq!(themed.calls[0].body, Some(json!({"theme": "{}"})));
        let removed = remove_project(&state, &project).unwrap();
        assert_eq!(sent(&removed), ("DELETE", "/v1/spaces/p"));
        assert_eq!(removed.calls[0].headers[0].0, "idempotency-key");
        let gone = ProjectId::from("gone");
        assert!(remove_project(&state, &gone).is_err());
    }
}
