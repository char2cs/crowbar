pub(crate) mod draft;
pub(crate) mod folder;
pub(crate) mod landing;
pub(crate) mod new_chat;

use daemonapi::Call;
use serde_json::json;
use sidebar::{HostId, ProjectId};

use crate::live::PendingRow;
use crate::live::PlanError;
use crate::live::State;
use crate::live::Surface;
use crate::plan::Plan;
use crate::plan::after::After;
use crate::reads::host_of;
use crate::rows::default_workspace;
use crate::rows::target::Kind;
use crate::rows::target::{Target, resolve};

const NEW_THREAD: &str = "New thread";
pub(crate) const PARENT_ID: &str = "parentId";
const NAME: &str = "name";

pub(crate) fn home_thread(
    state: &State,
    project: &ProjectId,
    id: &str,
    surface: Surface,
) -> Result<Plan, PlanError> {
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let body = thread_body(id, ("", ""), surface);
    let path = daemonapi::Route::threads(project.as_str());
    let row = pending(id, (project.as_str(), "", ""));
    Ok(Plan::of(&slot.spec.id, vec![Call::post(path).json(body)])
        .showing(row)
        .then(After::open_chat(id, project.as_str()))
        .with_provider())
}

pub(crate) fn thread(
    state: &State,
    row: &str,
    id: &str,
) -> Result<Plan, PlanError> {
    let target = resolve(state, row).ok_or(PlanError::RowNotLoaded)?;
    let parent = parent_chat(&target)?;
    let under = parent_thread(&target)?;
    let body = thread_body(id, (&folder_of(&target), &under), Surface::Default);
    let path = daemonapi::Route::threads(&target.project);
    let host = host_id(state, &target)?;
    let pending = pending(id, (&target.project, &target.repo, &parent));
    Ok(Plan::of(&host, vec![Call::post(path).json(body)])
        .showing(pending)
        .then(After::open_chat(id, &target.project))
        .with_provider())
}

pub(crate) fn folder_of(target: &Target) -> String {
    match target.kind {
        Kind::Folder => target.id.clone(),
        _ => target.repo.clone(),
    }
}

fn parent_thread(target: &Target) -> Result<String, PlanError> {
    if target.kind == Kind::Folder {
        return Ok(String::new());
    }
    parent_chat(target)
}

pub(crate) fn parent_chat(target: &Target) -> Result<String, PlanError> {
    if matches!(target.kind, Kind::Branch { .. }) {
        return target.chat().map(str::to_owned);
    }
    Ok(target.id.clone())
}

pub(crate) fn space(
    (name, folder): (&str, &str),
    host: &HostId,
    id: &str,
) -> Plan {
    let call = Call::post(daemonapi::Route::spaces())
        .json(json!({NAME: name, "path": folder}))
        .idempotent(id);
    Plan::of(host.as_str(), vec![call])
        .then(After::SelectProject(id.to_owned()))
        .adding(folder)
}

pub(crate) fn repo(
    state: &State,
    project: Option<&ProjectId>,
    (path, name): (&str, &str),
) -> Result<Plan, PlanError> {
    let project = project.ok_or(PlanError::NoSpaceOpen)?;
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let base = std::path::Path::new(path)
        .file_name()
        .and_then(std::ffi::OsStr::to_str);
    let name = Some(name.trim())
        .filter(|name| !name.is_empty())
        .or(base)
        .ok_or(PlanError::FolderHasNoName)?;
    let call = Call::post(format!("/v0/projects/{}/repos", project.as_str()))
        .json(json!({NAME: name, "path": path}))
        .idempotent(&daemonapi::Uuid::random().to_string());
    let title = format!("Add \u{201c}{name}\u{201d} failed");
    Ok(Plan::of(&slot.spec.id, vec![call])
        .adding(path)
        .failing_as(Some(title)))
}

pub(crate) fn workspace_for(
    state: &State,
    target: &Target,
) -> Result<String, PlanError> {
    if let Some(workspace) = target.workspace().filter(|workspace| !workspace.is_empty()) {
        return Ok(workspace.to_owned());
    }
    let slot = host_of(state, &target.project).ok_or(PlanError::SpaceNotLoaded)?;
    default_workspace(&slot.store, (&target.project, &target.repo))
        .map(|ws| ws.id.clone())
        .ok_or(PlanError::NoWorkspaceToRunIn)
}

pub(crate) fn host_id(
    state: &State,
    target: &Target,
) -> Result<String, PlanError> {
    host_of(state, &target.project)
        .map(|slot| slot.spec.id.clone())
        .ok_or(PlanError::SpaceNotLoaded)
}

pub(crate) fn thread_body(
    id: &str,
    (folder, parent): (&str, &str),
    surface: Surface,
) -> serde_json::Value {
    let body = json!({"id": id, "provider": null, "folder": folder, "parentThreadId": parent});
    if surface == Surface::Terminal {
        return with_field(body, "surface", json!("terminal"));
    }
    body
}

fn with_field(
    mut body: serde_json::Value,
    key: &str,
    value: serde_json::Value,
) -> serde_json::Value {
    if let serde_json::Value::Object(map) = &mut body {
        map.insert(key.to_owned(), value);
    }
    body
}

fn pending(
    id: &str,
    (project, scope, parent): (&str, &str, &str),
) -> PendingRow {
    PendingRow {
        id: id.to_owned(),
        label: NEW_THREAD.to_owned(),
        project: project.to_owned(),
        scope: scope.to_owned(),
        parent: parent.to_owned(),
        failure: None,
        operation: None,
    }
}

#[cfg(test)]
mod tests {
    use sidebar::ProjectId;

    use super::*;
    use crate::live::HostSpec;
    use crate::live::Surface;
    use crate::test_support::{state, state_on};

    fn body_of(plan: &Plan) -> serde_json::Value {
        plan.calls[0].body.clone().unwrap()
    }

    #[test]
    fn a_thread_is_made_in_its_space_under_the_folder_and_thread_it_was_made_from() {
        let (state, _) = state();
        let cases = [("t", "r", "t"), ("bo", "r", "bo"), ("f", "f", "")];
        for (row, folder, parent) in cases {
            let plan = thread(&state, row, "n").unwrap();
            let body = body_of(&plan);
            assert_eq!(plan.calls[0].path, "/v1/spaces/p/threads", "{row}");
            assert_eq!(
                (body["folder"].as_str(), body["parentThreadId"].as_str()),
                (Some(folder), Some(parent)),
                "{row}"
            );
            assert!(body.get("workspaceId").is_none(), "{row}");
        }
    }

    #[test]
    fn a_home_thread_sits_at_the_space_level_and_a_terminal_one_asks_for_the_terminal() {
        let (state, _) = state();
        let project = ProjectId::from("p");
        let home = home_thread(&state, &project, "n", Surface::Default).unwrap();
        let body = body_of(&home);
        assert_eq!(home.host, "local");
        assert_eq!(home.calls[0].path, "/v1/spaces/p/threads");
        assert_eq!(
            (body["folder"].as_str(), body["parentThreadId"].as_str()),
            (Some(""), Some(""))
        );
        let terminal = home_thread(&state, &project, "n", Surface::Terminal).unwrap();
        assert_eq!(body_of(&terminal)["surface"].as_str(), Some("terminal"));
        assert!(home_thread(&state, &ProjectId::from("gone"), "n", Surface::Default).is_err());
    }

    #[test]
    fn a_space_is_created_under_the_id_the_shell_minted() {
        let plan = space(("Web", "/srv/app"), &HostId::from("local"), "s1");
        let call = &plan.calls[0];
        assert_eq!(call.path, "/v1/spaces");
        assert_eq!(call.body.clone().unwrap()["name"], "Web");
        let key = ("idempotency-key".to_owned(), "s1".to_owned());
        assert!(call.headers.contains(&key));
        assert_eq!(plan.after, After::SelectProject("s1".into()));
        assert_eq!(plan.adding.as_deref(), Some("/srv/app"));
    }

    #[test]
    fn a_repo_is_added_on_the_host_of_its_space_local_or_remote() {
        let remote = HostSpec {
            id: "box".into(),
            name: "Box".into(),
            endpoint: Some("box.lan:7000".into()),
        };
        for spec in [None, Some(remote)] {
            let (state, _) = spec.map_or_else(state, state_on);
            let host = state.hosts[0].spec.id.clone();
            let project = ProjectId::from("p");
            let plan = repo(&state, Some(&project), ("/srv/app/", " ")).unwrap();
            let call = &plan.calls[0];
            assert_eq!(plan.host, host);
            assert_eq!(call.body.clone().unwrap()["name"], "app");
            assert_eq!(call.body.clone().unwrap()["path"], "/srv/app/");
        }
    }

    #[test]
    fn a_named_repo_fails_under_its_title_and_needs_an_open_space_and_a_named_folder() {
        let (state, _) = state();
        let project = ProjectId::from("p");
        let plan = repo(&state, Some(&project), ("/srv/app", "Web")).unwrap();
        assert_eq!(plan.calls[0].body.clone().unwrap()["name"], "Web");
        assert_eq!(
            plan.failure.as_deref(),
            Some("Add \u{201c}Web\u{201d} failed")
        );
        assert_eq!(plan.adding.as_deref(), Some("/srv/app"));
        assert!(repo(&state, None, ("/srv/app", "")).is_err());
        assert!(repo(&state, Some(&project), ("/", "")).is_err());
        assert!(repo(&state, Some(&ProjectId::from("gone")), ("/srv/app", "")).is_err());
    }
}
