use sidebar::{Command, ProjectId};

use crate::model::live::DraftThread;
use crate::model::live::Files;
use crate::model::live::Follower;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::live::Surface;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::{
    agent as plan_agent,
    execution::owner::owner_action as plan_owner,
    icon as plan_icon,
    mutation::create as plan_create,
    mutation::create::{
        draft as plan_draft, folder as plan_folder, landing, new_chat as plan_new_chat,
    },
    mutation::edit as plan_edit,
    mutation::operation_retry as plan_retry,
    mutation::relocate as plan_move,
    mutation::space_edit as plan_space,
    row_action as plan_row,
};
use crate::model::sidebar::reads::active_project;

pub(crate) fn plan(
    (state, files): (&State, &dyn Files),
    follower: Follower,
    command: &Command,
) -> Result<Plan, PlanError> {
    let id = daemonapi::Uuid::random().to_string();
    let failure = crate::model::sidebar::plan::failure_title(state, command);
    let landed = |plan: Plan| plan.landing_on(landing::of(state, command));
    let plan = match command {
        Command::NewChat(project) => {
            plan_new_chat::plan((state, follower), project, &id).map(landed)
        },
        Command::NewThread(_)
        | Command::NewTerminalThread(_)
        | Command::ComposeThread(_)
        | Command::Thread(_)
        | Command::CreateFolder(_)
        | Command::CreateNamedFolder { .. }
        | Command::CreateSpace { .. }
        | Command::CreateThemedSpace { .. }
        | Command::CreateSpaceWithIcon { .. } => creation((state, files), command, &id).map(landed),
        other => edit((state, files), other),
    };
    plan.map(|plan| plan.failing_as(failure))
}

fn drafts(
    state: &State,
    command: &Command,
) -> bool {
    landing::of(state, command) == Surface::Default
}

fn not_data(command: &Command) -> PlanError {
    PlanError::NotADataCommand(format!("{command:?}"))
}

fn thread(
    (state, command): (&State, &Command),
    id: &str,
) -> Result<Plan, PlanError> {
    match command {
        Command::NewThread(project) if drafts(state, command) => plan_draft::home(state, project),
        Command::NewThread(project) => {
            plan_create::home_thread(state, project, id, Surface::Default)
        },
        Command::NewTerminalThread(project) => {
            plan_create::home_thread(state, project, id, Surface::Terminal)
        },
        Command::ComposeThread(project) => composed(state, project, id),
        Command::Thread(row) if drafts(state, command) => {
            plan_draft::or_thread(state, row.as_str())
        },
        Command::Thread(row) => plan_create::thread(state, row.as_str(), id),
        other => Err(not_data(other)),
    }
}

fn composed(
    state: &State,
    project: &ProjectId,
    id: &str,
) -> Result<Plan, PlanError> {
    let (_, draft) = plan_draft::home_draft(state, project)?;
    let plan = plan_create::home_thread(state, project, id, Surface::Terminal)?;
    let chat = DraftThread {
        id: id.to_owned(),
        ..draft
    };
    Ok(plan.then(After::ComposeChat(chat)))
}

fn creation(
    (state, files): (&State, &dyn Files),
    command: &Command,
    id: &str,
) -> Result<Plan, PlanError> {
    match command {
        Command::NewThread(_)
        | Command::NewTerminalThread(_)
        | Command::ComposeThread(_)
        | Command::Thread(_) => thread((state, command), id),
        Command::CreateFolder(row) => {
            let active = active_project(state);
            plan_folder::folder(
                state,
                row.as_ref().map(sidebar::RowId::as_str),
                (active.as_ref(), id),
            )
        },
        Command::CreateNamedFolder {
            space,
            within,
            name,
        } => {
            let row = within.as_ref().map(sidebar::RowId::as_str);
            plan_folder::named_folder(state, (row, Some(space)), id, name)
        },
        other => space(files, other, id),
    }
}

fn space(
    files: &dyn Files,
    command: &Command,
    id: &str,
) -> Result<Plan, PlanError> {
    match command {
        Command::CreateSpace { name, folder, host } => {
            Ok(plan_create::space((name, folder), host, id))
        },
        Command::CreateThemedSpace {
            name,
            folder,
            host,
            theme,
        } => {
            let plan = plan_create::space((name, folder), host, id);
            Ok(plan_create::themed(plan, theme))
        },
        Command::CreateSpaceWithIcon {
            name,
            folder,
            host,
            icon,
        } => {
            let mut plan = plan_create::space((name, folder), host, id);
            plan.calls
                .extend(plan_icon::calls(files, &plan_icon::space_route(id), icon)?);
            Ok(plan)
        },
        other => Err(not_data(other)),
    }
}

fn edit(
    (state, files): (&State, &dyn Files),
    command: &Command,
) -> Result<Plan, PlanError> {
    match command {
        Command::DeleteProject(project) => plan_space::remove_project(state, project),
        Command::Rename { row, name } => plan_edit::rename(state, (row.as_str(), name)),
        Command::RenameProject { project, name } => {
            plan_space::rename_project(state, (project, name))
        },
        Command::SetSpaceTheme { project, theme } => {
            plan_space::theme_project(state, (project, theme))
        },
        Command::CommitRemoval(row) => plan_edit::remove(state, row),
        Command::RetryOperation(operation) => plan_retry::retry_operation(state, operation),
        Command::CancelOperation(operation) => plan_retry::cancel_operation(state, operation),
        Command::SetSpaceIcon { project, icon } => plan_icon::space((state, files), project, icon),
        Command::KillAgent(row) => plan_agent::kill(state, row),
        Command::OwnerAction { .. } => plan_owner::run((state, files), command),
        Command::RunRowAction { .. }
        | Command::RunHeldRowAction { .. }
        | Command::CloseModal(_) => plan_row::run(state, command),
        Command::CancelMove(row) => plan_edit::cancel_move(state, row.as_str()),
        Command::Dismiss(row) => plan_edit::dismiss(state, row.as_str()),
        Command::MoveTo { row, target } => plan_move::drop_row(
            state,
            (row.as_str(), target.as_str()),
            sidebar::DropMode::Into,
        ),
        Command::Drop { row, target, mode } => {
            plan_move::drop_row(state, (row.as_str(), target.as_str()), *mode)
        },
        other => Err(not_data(other)),
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{DropMode, HostId, RowId};

    use super::*;
    use crate::test_support::{FakeFiles, state};

    fn plan_of(command: &Command) -> Result<Plan, PlanError> {
        let (state, _) = state();
        plan((&state, &FakeFiles::default()), Follower::MAIN, command)
    }

    #[test]
    fn a_plan_carries_the_title_its_failure_is_shown_under() {
        let cancel = plan_of(&Command::CancelMove(RowId::from("t"))).unwrap();
        assert_eq!(cancel.failure.as_deref(), Some("Cancel move"));
    }

    #[test]
    fn a_plain_new_thread_opens_a_draft_and_sends_nothing() {
        for command in [
            Command::NewThread(ProjectId::from("p")),
            Command::Thread(RowId::from("bo")),
        ] {
            let plan = plan_of(&command).unwrap();
            assert!(plan.calls.is_empty(), "{command:?}: {:?}", plan.calls);
            assert!(
                matches!(plan.after, After::OpenDraft(_)),
                "{command:?}: {:?}",
                plan.after
            );
        }
    }

    #[test]
    fn the_new_chat_chord_makes_its_chat_in_the_focused_chats_workspace() {
        let (mut state, _) = state();
        state.panels.follow(Follower::MAIN, Some("bo".into()));
        let plan = plan(
            (&state, &FakeFiles::default()),
            Follower::MAIN,
            &Command::NewChat(ProjectId::from("p")),
        )
        .unwrap();
        let call = &plan.calls[0];
        assert_eq!(
            (call.method, call.path.as_str()),
            ("POST", "/v1/spaces/p/threads")
        );
        assert_eq!(call.body.as_ref().unwrap()["folder"], "b");
        assert!(plan.needs_provider);
    }

    #[test]
    fn a_new_thread_on_the_terminal_by_default_is_created_at_once() {
        let (state, _) = state();
        state.settings.install(|key, _| {
            (key.as_str() == "chatIsDefaultPresentation").then_some(settings::Value::Bool(false))
        });
        let plan = plan(
            (&state, &FakeFiles::default()),
            Follower::MAIN,
            &Command::NewThread(ProjectId::from("p")),
        )
        .unwrap();
        let call = &plan.calls[0];
        assert_eq!(
            (call.method, call.path.as_str()),
            ("POST", "/v1/spaces/p/threads")
        );
        let id = call.body.as_ref().unwrap()["id"].as_str().unwrap();
        assert_eq!(plan.after, After::open_chat(id, "p"));
    }

    fn command(
        verb: &str,
        row: &str,
    ) -> Command {
        let row = RowId::from(row);
        let name = "x".to_owned();
        match verb {
            "rename" => Command::Rename { row, name },
            "remove" => Command::CommitRemoval(row),
            "cancel" => Command::CancelMove(row),
            "rename-space" => Command::RenameProject {
                project: ProjectId::from(row.as_str()),
                name,
            },
            "theme-space" => Command::SetSpaceTheme {
                project: ProjectId::from(row.as_str()),
                theme: "{}".into(),
            },
            _ => Command::DeleteProject(ProjectId::from("p")),
        }
    }

    type Route = (&'static str, &'static str, &'static str, &'static str);

    const CASES: [Route; 9] = [
        ("rename-space", "p", "PATCH", "/v1/spaces/p"),
        ("theme-space", "p", "PATCH", "/v1/spaces/p"),
        ("rename", "t", "POST", "THREADS/t/rename"),
        ("rename", "f", "PATCH", "/v1/spaces/p/folders/f"),
        ("rename", "rdo", "PATCH", "/v1/spaces/p/folders/r"),
        ("remove", "t", "DELETE", "THREADS/t"),
        ("remove", "bo", "DELETE", "THREADS/bo"),
        ("cancel", "t", "POST", "THREADS/t/move/cancel"),
        ("delete", "p", "DELETE", "/v1/spaces/p"),
    ];

    #[test]
    fn each_row_command_names_its_daemon_route() {
        let threads = "/v1/spaces/p/threads";
        for (verb, row, method, path) in CASES {
            let plan = plan_of(&command(verb, row)).unwrap();
            let call = &plan.calls[0];
            assert_eq!(
                (call.method, call.path.clone()),
                (method, path.replace("THREADS", threads)),
                "{verb} {row}"
            );
        }
    }

    #[test]
    fn a_folder_is_created_under_its_parent() {
        let folder = plan_of(&Command::CreateFolder(Some(RowId::from("f")))).unwrap();
        assert_eq!(folder.calls[0].path, "/v1/spaces/p/folders");
        assert_eq!(folder.calls[0].body.as_ref().unwrap()["parentId"], "f");
    }

    #[test]
    fn a_space_is_created_under_an_idempotency_key_and_selected_after() {
        let command = Command::CreateSpace {
            name: "N".into(),
            folder: "/x".into(),
            host: HostId::from("local"),
        };
        let plan = plan_of(&command).unwrap();
        let key = plan.calls[0].headers[0].1.clone();
        assert_eq!(plan.after, After::SelectProject(key));
    }

    #[test]
    fn a_space_made_with_a_theme_has_it_from_its_first_call() {
        let plan = plan_of(&Command::CreateThemedSpace {
            name: "N".into(),
            folder: "/x".into(),
            host: HostId::from("local"),
            theme: "{}".into(),
        })
        .unwrap();
        assert_eq!(plan.calls.len(), 1);
        let body = plan.calls[0].body.clone().unwrap();
        let wanted = serde_json::json!({"name": "N", "path": "/x", "theme": "{}"});
        assert_eq!(body, wanted);
    }

    #[test]
    fn moves_resolve_to_a_placement_and_unknown_rows_are_refused() {
        let moved = plan_of(&Command::Drop {
            row: RowId::from("t"),
            target: RowId::from("f"),
            mode: DropMode::Into,
        })
        .unwrap();
        assert_eq!(moved.calls[0].method, "PATCH");
        assert!(plan_of(&Command::CancelMove(RowId::from("ghost"))).is_err());
        assert!(plan_of(&Command::OpenSettings).is_err());
    }
}
