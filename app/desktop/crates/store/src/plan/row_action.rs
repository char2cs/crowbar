use sidebar::Command;

use crate::extensions::{ActionCall, ActionOrigin, ActionTarget};
use crate::live::PlanError;
use crate::live::State;
use crate::plan::Plan;
use crate::plan::edit::locate;
use crate::rows::target::Kind;

pub(crate) fn run(
    state: &State,
    command: &Command,
) -> Result<Plan, PlanError> {
    let Command::RunRowAction {
        row,
        extension,
        action,
    } = command
    else {
        return Err(PlanError::NotADataCommand(format!("{command:?}")));
    };
    let (target, host) = locate(state, row.as_str())?;
    let (folder, thread) = match &target.kind {
        Kind::Folder => (Some(target.id.clone()), None),
        _ => (None, target.chat().ok().map(str::to_owned)),
    };
    let call = ActionCall {
        extension: extension.clone(),
        action: action.clone(),
        values: None,
        origin: ActionOrigin::User,
        target: ActionTarget {
            space: Some(target.project.clone()),
            folder,
            thread,
        },
    };
    Ok(Plan::of(&host, vec![call.call()]))
}

#[cfg(test)]
mod tests {
    use serde_json::json;
    use sidebar::RowId;

    use super::*;
    use crate::test_support::state;

    fn run_on(row: &str) -> Result<Plan, PlanError> {
        let (state, _) = state();
        run(
            &state,
            &Command::RunRowAction {
                row: RowId::from(row),
                extension: "git".into(),
                action: "git.detach".into(),
            },
        )
    }

    #[test]
    fn a_row_runs_the_owners_action_on_its_folder_or_thread() {
        let cases = [
            ("f", json!({"spaceId": "p", "folderId": "f"})),
            ("t", json!({"spaceId": "p", "threadId": "t"})),
        ];
        for (row, target) in cases {
            let plan = run_on(row).unwrap();
            let call = &plan.calls[0];
            assert_eq!(
                (plan.host.as_str(), call.method, call.path.as_str()),
                ("local", "POST", "/v1/ext/git/action"),
                "{row}"
            );
            let mut wanted = json!({"id": "git.detach", "origin": "user"});
            wanted
                .as_object_mut()
                .unwrap()
                .extend(target.as_object().unwrap().clone());
            assert_eq!(call.body, Some(wanted), "{row}");
        }
        assert!(run_on("ghost").is_err());
    }
}
