use daemonapi::Call;
use serde_json::json;
use sidebar::ProjectId;

use crate::model::live::Intent;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::owner::owner_target::ids_of;
use crate::model::sidebar::plan::mutation::create::{PARENT_ID, host_id};
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::rows::spaces::target::resolve;

const NEW_FOLDER: &str = "New folder";
const NAME: &str = "name";
const ID: &str = "id";

pub(crate) fn folder(
    state: &State,
    row: Option<&str>,
    (project, id): (Option<&ProjectId>, &str),
) -> Result<Plan, PlanError> {
    let naming = After::NameFolder {
        id: id.to_owned(),
        name: NEW_FOLDER.to_owned(),
    };
    Ok(named_folder(state, (row, project), id, NEW_FOLDER)?.then(naming))
}

pub(crate) fn named_folder(
    state: &State,
    within: (Option<&str>, Option<&ProjectId>),
    id: &str,
    name: &str,
) -> Result<Plan, PlanError> {
    let (row, project) = within;
    let (space, parent, host) =
        row.map_or_else(|| at_top(state, project), |row| beside(state, row))?;
    let call = Call::post(daemonapi::Route::folders(&space))
        .json(json!({ID: id, NAME: name, PARENT_ID: parent}))
        .idempotent(id);
    let made = Intent::FolderMade {
        space,
        folder: id.to_owned(),
        parent,
        name: name.to_owned(),
    };
    Ok(Plan::of(&host, vec![call]).intending(made))
}

type FolderPlace = (String, String, String);

fn beside(
    state: &State,
    row: &str,
) -> Result<FolderPlace, PlanError> {
    let target = resolve(state, row).ok_or(PlanError::RowNotLoaded)?;
    let parent = ids_of(state, &target)?.folder.unwrap_or_default();
    let host = host_id(state, &target)?;
    Ok((target.project, parent, host))
}

fn at_top(
    state: &State,
    project: Option<&ProjectId>,
) -> Result<FolderPlace, PlanError> {
    let project = project.ok_or(PlanError::NoSpaceOpen)?;
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    Ok((
        project.as_str().to_owned(),
        String::new(),
        slot.spec.id.clone(),
    ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    fn parent_of(plan: &Plan) -> &serde_json::Value {
        &plan.calls[0].body.as_ref().unwrap()["parentId"]
    }

    #[test]
    fn a_folder_is_made_under_the_id_the_shell_minted_at_the_top_or_beside_a_row() {
        let (state, _) = state();
        let project = ProjectId::from("p");
        let root = folder(&state, None, (Some(&project), "n")).unwrap();
        let body = root.calls[0].body.as_ref().unwrap();
        let key = ("idempotency-key".to_owned(), "n".to_owned());
        assert_eq!(root.calls[0].path, "/v1/spaces/p/folders");
        assert_eq!(
            (body["id"].as_str(), body["name"].as_str()),
            (Some("n"), Some("New folder"))
        );
        assert!(root.calls[0].headers.contains(&key));
        let naming = After::NameFolder {
            id: "n".into(),
            name: "New folder".into(),
        };
        assert_eq!(root.after, naming);
        let cases = [
            (None, ""),
            (Some("f"), "f"),
            (Some("b"), "b"),
            (Some("t"), ""),
            (Some("bo"), "b"),
            (Some("rdo"), "r"),
            (Some("hc"), ""),
        ];
        for (row, parent) in cases {
            let plan = folder(&state, row, (Some(&project), "n")).unwrap();
            assert_eq!(parent_of(&plan), parent, "{row:?}");
        }
    }

    #[test]
    fn a_folder_that_has_its_name_is_not_named_again() {
        let (state, _) = state();
        let project = ProjectId::from("p");
        let made = named_folder(&state, (Some("f"), Some(&project)), "n", "Ideas").unwrap();
        let body = made.calls[0].body.as_ref().unwrap();
        assert_eq!(body["name"].as_str(), Some("Ideas"));
        assert_eq!(parent_of(&made), "f");
        assert_eq!(made.after, After::Nothing);
    }

    #[test]
    fn a_folder_needs_an_open_space_or_a_loaded_row() {
        let (state, _) = state();
        assert!(folder(&state, None, (None, "n")).is_err());
        assert!(folder(&state, Some("ghost"), (None, "n")).is_err());
        let gone = ProjectId::from("gone");
        assert!(folder(&state, None, (Some(&gone), "n")).is_err());
    }
}
